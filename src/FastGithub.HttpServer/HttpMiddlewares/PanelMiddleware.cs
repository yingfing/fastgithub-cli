using FastGithub.Configuration;
using FastGithub.FlowAnalyze;
using FastGithub.HttpServer.Certs;
using FastGithub.HttpServer.TcpMiddlewares;
using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.Options;
using System;
using System.Collections.Generic;
using System.Net;
using System.IO;
using System.Text;
using System.Text.Json;
using System.Text.Json.Nodes;
using System.Threading.Tasks;
using Microsoft.Extensions.Hosting;

namespace FastGithub.HttpServer.HttpMiddlewares
{
    /// <summary>
    /// Web 管理面板 + 强制门户（首次连接要求下载自签 CA 证书）
    /// </summary>
    sealed class PanelMiddleware
    {
        private readonly CertService certService;
        private readonly FastGithubConfig config;
        private readonly IOptionsMonitor<FastGithubOptions> options;
        private readonly IFlowAnalyzer flowAnalyzer;
        private readonly IHostEnvironment hostEnvironment;

        public PanelMiddleware(
            CertService certService,
            FastGithubConfig config,
            IOptionsMonitor<FastGithubOptions> options,
            IFlowAnalyzer flowAnalyzer,
            IHostEnvironment hostEnvironment,
            CaptivePortalState captivePortalState)
        {
            this.certService = certService;
            this.config = config;
            this.options = options;
            this.flowAnalyzer = flowAnalyzer;
            this.hostEnvironment = hostEnvironment;
            this.captivePortalState = captivePortalState;
        }

        public async Task InvokeAsync(HttpContext context, RequestDelegate next)
        {
            var path = context.Request.Path.Value?.ToLowerInvariant() ?? "/";

            // 代理/反代请求（CONNECT 或其它协议）
            var proxyFeature = context.Features.Get<IHttpProxyFeature>();
            if (proxyFeature != null && proxyFeature.ProxyProtocol != ProxyProtocol.None)
            {
                var mitmHttps = context.Request.IsHttps;

                // 强制门户：Kestrel 已 TLS 终结的 https 请求（代理 MITM / 透明反代），
                // 目标非加速清单域名且客户端未通过证书自检时，引导到面板安装证书
                if (mitmHttps
                    && path.StartsWith("/panel") == false
                    && this.captivePortalState.ShouldIntercept(this.options.CurrentValue, this.config, context.Request.Host.Host, context.Connection.RemoteIpAddress ?? IPAddress.Loopback))
                {
                    context.Response.StatusCode = 302;
                    context.Response.Headers.Location = $"/panel?from={Uri.EscapeDataString($"{context.Request.Scheme}://{context.Request.Host}{context.Request.Path}{context.Request.QueryString}")}";
                    return;
                }

                // MITM origin 上的面板自身请求（/panel*）落穿到下方 switch 处理
                if (mitmHttps == false || path.StartsWith("/panel") == false)
                {
                    await next(context);
                    return;
                }
            }

            switch (path)
            {
                case "/":
                case "/panel":
                    context.Response.ContentType = "text/html;charset=utf-8";
                    await context.Response.WriteAsync(PanelHtml.Html);
                    return;

                // PAC 移到 /pac（原 / 路径让位给面板）
                case "/pac":
                    await context.Response.WriteAsync(this.CreateProxyPac(context.Request.Host));
                    return;

                case "/panel/cert":
                    await this.ServeCert(context);
                    return;

                case "/panel/api/status":
                    context.Response.ContentType = "application/json;charset=utf-8";
                    await context.Response.WriteAsync(this.GetStatus(context));
                    return;

                case "/panel/api/cert-ok":
                    if (string.Equals(context.Request.Method, "POST"))
                    {
                        this.captivePortalState.MarkOk(context.Connection.RemoteIpAddress ?? IPAddress.Loopback);
                        context.Response.StatusCode = 200;
                        await context.Response.WriteAsync("ok");
                        return;
                    }
                    break;

                case "/panel/api/cert-fail":
                    if (string.Equals(context.Request.Method, "POST"))
                    {
                        this.captivePortalState.MarkFail(context.Connection.RemoteIpAddress ?? IPAddress.Loopback);
                        context.Response.StatusCode = 200;
                        await context.Response.WriteAsync("ok");
                        return;
                    }
                    break;

                case "/panel/api/config":
                    if (string.Equals(context.Request.Method, "POST"))
                    {
                        await this.SetConfig(context);
                        return;
                    }
                    break;

                default:
                    // 非 / 前缀的普通请求交给后续管线（PAC 兼容域等）
                    await next(context);
                    return;
            }
        }

        /// <summary>
        /// 强制门户状态（与 TunnelMiddleware 共享）
        /// </summary>
        private readonly CaptivePortalState captivePortalState;

        private async Task ServeCert(HttpContext context)
        {
            var file = this.certService.CaCerFilePath;
            if (!File.Exists(file))
            {
                context.Response.StatusCode = 404;
                await context.Response.WriteAsync("CA 证书尚未生成");
                return;
            }
            context.Response.ContentType = OperatingSystem.IsLinux() ? "application/x-x509-ca-cert" : "application/x-x509-ca-cert";
            context.Response.Headers.Add("Content-Disposition", $"attachment;filename={Path.GetFileName(file)}");
            await context.Response.SendFileAsync(file);
        }

        /// <summary>
        /// 修改配置（面板用）：写入 appsettings.json，OptionsMonitor 热重载即时生效。
        /// 仅允许 FastGithub: 前缀的键，防任意文件配置注入。
        /// </summary>
        private async Task SetConfig(HttpContext context)
        {
            using var doc = await JsonDocument.ParseAsync(context.Request.Body);
            var key = doc.RootElement.TryGetProperty("key", out var k) ? k.GetString() : null;
            if (string.IsNullOrWhiteSpace(key) || !key.StartsWith("FastGithub:"))
            {
                context.Response.StatusCode = 400;
                await context.Response.WriteAsync("无效的配置项");
                return;
            }

            // value 可以是字符串，也可以是字符串数组（如 FastGithub:DohEndpoints 多节点列表）
            JsonNode? valueNode;
            if (doc.RootElement.TryGetProperty("value", out var v))
            {
                if (v.ValueKind == JsonValueKind.Array)
                {
                    var array = new JsonArray();
                    foreach (var item in v.EnumerateArray())
                    {
                        var s = item.GetString();
                        if (!string.IsNullOrWhiteSpace(s)) array.Add(s);
                    }
                    valueNode = array;
                }
                else
                {
                    valueNode = JsonValue.Create(v.ToString());
                }
            }
            else
            {
                context.Response.StatusCode = 400;
                await context.Response.WriteAsync("无效的配置项");
                return;
            }

            try
            {
                // 面板配置独立存放于 appsettings/appsettings.panel.json：
                // 1. 启动时 ConfigureConfiguration 会加载 appsettings/*.json 且 reloadOnChange 开启，写入即热生效；
                // 2. 不回写带注释的主 appsettings.json，避免注释丢失与解析冲突
                var dir = Path.Combine(this.hostEnvironment.ContentRootPath, "appsettings");
                Directory.CreateDirectory(dir);
                var path = Path.Combine(dir, "appsettings.panel.json");

                var root = File.Exists(path)
                    ? JsonNode.Parse(File.ReadAllText(path),
                        documentOptions: new JsonDocumentOptions { CommentHandling = JsonCommentHandling.Skip, AllowTrailingCommas = true }) as JsonObject ?? new JsonObject()
                    : new JsonObject();

                var node = root;
                var segments = key.Split(':');
                for (var i = 0; i < segments.Length - 1; i++)
                {
                    if (node[segments[i]] is not JsonObject child)
                    {
                        child = new JsonObject();
                        node[segments[i]] = child;
                    }
                    node = child;
                }
                node[segments[^1]] = valueNode;
                File.WriteAllText(path, root.ToJsonString(new JsonSerializerOptions { WriteIndented = true }));

                context.Response.StatusCode = 200;
                await context.Response.WriteAsync("ok");
            }
            catch (System.Exception ex)
            {
                context.Response.StatusCode = 500;
                await context.Response.WriteAsync(ex.Message);
            }
        }

        private string GetStatus(HttpContext context)
        {            var o = this.options.CurrentValue;
            var stat = this.flowAnalyzer.GetFlowStatistics();
            return System.Text.Json.JsonSerializer.Serialize(new
            {
                port = o.HttpProxyPort,
                listen = o.ListenAddress,
                dnsMode = o.DnsMode,
                dnsListen = o.DnsListenAddress,
                captivePortal = o.CaptivePortal,
                autoFallback = o.AutoFallback,
                autoFallbackCount = this.config.DynamicDomainCount,
                autoFallbackMax = o.AutoFallbackMaxDomains,
                dohEndpoints = o.DohEndpoints is { Count: > 0 } eps ? (System.Collections.Generic.IEnumerable<string>)eps : FastGithubOptions.DefaultDohEndpoints,
                domains = this.config.GetDomainPatterns().Length,
                upBytes = stat.TotalWrite,
                downBytes = stat.TotalRead,
                readRate = stat.ReadRate,
                writeRate = stat.WriteRate,
            });
        }

        private string CreateProxyPac(HostString proxyHost)
        {
            var buidler = new StringBuilder();
            buidler.AppendLine("function FindProxyForURL(url, host){");
            buidler.AppendLine($"    var fastgithub = 'PROXY {proxyHost}';");
            foreach (var domain in this.config.GetDomainPatterns())
            {
                buidler.AppendLine($"    if (shExpMatch(host, '{domain}')) return fastgithub;");
            }
            buidler.AppendLine("    return 'DIRECT';");
            buidler.AppendLine("}");
            return buidler.ToString();
        }
    }
}
