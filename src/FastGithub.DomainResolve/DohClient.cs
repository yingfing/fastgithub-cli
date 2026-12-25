using Microsoft.Extensions.Logging;
using Microsoft.Extensions.Options;
using FastGithub.Configuration;
using System;
using System.Collections.Generic;
using System.Linq;
using System.Net;
using System.Net.Http;
using System.Text.Json;
using System.Threading;
using System.Threading.Tasks;

namespace FastGithub.DomainResolve
{
    /// <summary>
    /// 多节点 DoH 解析器
    /// 端点全部直连 IP（默认 Cloudflare/Google/阿里/DNSPod 共 6 个），不走域名解析，避免"解析域名所需域名"死锁；
    /// 所有节点并行查询、聚合去重，任一节点可用即可完成解析，无单点故障；
    /// 全部失败时返回空列表，由调用方回退 dnscrypt/fallback。
    /// </summary>
    sealed class DohClient
    {
        private readonly HttpClient httpClient = new() { Timeout = TimeSpan.FromSeconds(3d) };
        private readonly FastGithubConfig fastGithubConfig;
        private readonly IOptionsMonitor<FastGithubOptions> options;
        private readonly ILogger<DohClient> logger;

        public DohClient(
            FastGithubConfig fastGithubConfig,
            IOptionsMonitor<FastGithubOptions> options,
            ILogger<DohClient> logger)
        {
            this.fastGithubConfig = fastGithubConfig;
            this.options = options;
            this.logger = logger;
        }

        /// <summary>
        /// DoH 是否启用
        /// </summary>
        public bool Enabled => string.Equals(this.options.CurrentValue.DnsMode, "doh", StringComparison.OrdinalIgnoreCase);

        /// <summary>
        /// 解析域名：多节点并行查询并聚合结果，失败返回空列表
        /// </summary>
        public async Task<IList<IPAddress>> ResolveAsync(string domain, CancellationToken cancellationToken = default)
        {
            if (!this.Enabled) return Array.Empty<IPAddress>();
            var configured = this.options.CurrentValue.DohEndpoints;
            var endpoints = (configured == null || configured.Count == 0)
                ? (IReadOnlyList<string>)FastGithubOptions.DefaultDohEndpoints
                : (IReadOnlyList<string>)configured;
            if (endpoints.Count == 0) return Array.Empty<IPAddress>();

            try
            {
                // 全部节点并行查询，互为冗余；先成功的先返回，整体超时由 httpClient 控制
                var queries = endpoints.Select(e => this.QueryEndpointAsync(e, domain, cancellationToken));
                var results = await Task.WhenAll(queries);

                var addresses = results
                    .SelectMany(a => a)
                    .Distinct()
                    .ToList();
                return addresses;
            }
            catch (OperationCanceledException)
            {
                return Array.Empty<IPAddress>();
            }
            catch (Exception ex)
            {
                this.logger.LogWarning($"DoH 解析 {domain} 失败：{ex.Message}");
                return Array.Empty<IPAddress>();
            }
        }

        /// <summary>
        /// 查询单个 DoH 节点，失败返回空列表（不抛出，避免拖垮整体聚合）
        /// </summary>
        private async Task<IList<IPAddress>> QueryEndpointAsync(string endpoint, string domain, CancellationToken cancellationToken)
        {
            try
            {
                var url = $"{endpoint.TrimEnd('/')}?name={Uri.EscapeDataString(domain)}&type=A";
                using var request = new HttpRequestMessage(HttpMethod.Get, url);
                request.Headers.Accept.ParseAdd("application/dns-json");

                using var response = await this.httpClient.SendAsync(request, cancellationToken);
                response.EnsureSuccessStatusCode();

                var json = await response.Content.ReadAsStringAsync(cancellationToken);
                using var doc = JsonDocument.Parse(json);
                if (!doc.RootElement.TryGetProperty("Answer", out var answers)) return Array.Empty<IPAddress>();

                return answers.EnumerateArray()
                    .Where(a => a.TryGetProperty("type", out var t) && t.GetInt32() == 1)
                    .Select(a => a.GetProperty("data").GetString())
                    .Where(s => IPAddress.TryParse(s, out var _))
                    .Select(s => IPAddress.Parse(s!))
                    .ToList();
            }
            catch (Exception ex)
            {
                this.logger.LogWarning($"DoH 节点 {endpoint} 解析 {domain} 失败：{ex.Message}");
                return Array.Empty<IPAddress>();
            }
        }
    }
}
