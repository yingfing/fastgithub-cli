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
    /// Cloudflare DoH 解析器
    /// 直连 IP 端点（默认 https://1.1.1.1/dns-query），不走域名解析，避免"解析域名所需域名"死锁；
    /// JSON API（Accept: application/dns-json），失败由调用方回退 dnscrypt/fallback。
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
        /// 解析域名，失败返回空列表
        /// </summary>
        public async Task<IList<IPAddress>> ResolveAsync(string domain, CancellationToken cancellationToken = default)
        {
            if (!this.Enabled) return Array.Empty<IPAddress>();
            try
            {
                var endpoint = this.options.CurrentValue.DohEndpoint;
                var url = $"{endpoint}?name={Uri.EscapeDataString(domain)}&type=A";
                using var request = new HttpRequestMessage(HttpMethod.Get, url);
                request.Headers.Accept.ParseAdd("application/dns-json");

                using var response = await this.httpClient.SendAsync(request, cancellationToken);
                response.EnsureSuccessStatusCode();

                var json = await response.Content.ReadAsStringAsync(cancellationToken);
                using var doc = JsonDocument.Parse(json);
                var answers = doc.RootElement.GetProperty("Answer");
                var addresses = answers.EnumerateArray()
                    .Where(a => a.TryGetProperty("type", out var t) && t.GetInt32() == 1)
                    .Select(a => a.GetProperty("data").GetString())
                    .Where(s => IPAddress.TryParse(s, out var _))
                    .Select(s => IPAddress.Parse(s!))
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
    }
}
