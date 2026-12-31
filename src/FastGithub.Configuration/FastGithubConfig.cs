using Microsoft.Extensions.Options;
using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Linq;
using System.Net;

namespace FastGithub.Configuration
{
    /// <summary>
    /// FastGithub配置
    /// </summary>
    public class FastGithubConfig
    {
        private SortedDictionary<DomainPattern, DomainConfig> domainConfigs;
        private ConcurrentDictionary<string, DomainConfig?> domainConfigCache;

        /// <summary>
        /// http代理端口
        /// </summary>
        public int HttpProxyPort { get; set; }

        /// <summary>
        /// 回退的dns
        /// </summary>
        public IPEndPoint[] FallbackDns { get; set; }

        /// <summary>
        /// FastGithub配置
        /// </summary>
        /// <param name="options"></param>
        /// <param name="logger"></param>
        public FastGithubConfig(IOptionsMonitor<FastGithubOptions> options)
        {
            this.options = options;
            var opt = options.CurrentValue;

            this.HttpProxyPort = opt.HttpProxyPort;
            this.FallbackDns = opt.FallbackDns;
            this.domainConfigs = ConvertDomainConfigs(opt.DomainConfigs);
            this.domainConfigCache = new ConcurrentDictionary<string, DomainConfig?>();

            options.OnChange(opt => this.Update(opt));
        }

        private readonly IOptionsMonitor<FastGithubOptions> options;

        /// <summary>
        /// 更新配置
        /// </summary>
        /// <param name="options"></param>
        private void Update(FastGithubOptions options)
        {
            this.HttpProxyPort = options.HttpProxyPort;
            this.FallbackDns = options.FallbackDns;
            this.domainConfigs = ConvertDomainConfigs(options.DomainConfigs);
            this.domainConfigCache = new ConcurrentDictionary<string, DomainConfig?>();
        }

        /// <summary>
        /// 配置转换
        /// </summary>
        /// <param name="domainConfigs"></param>
        /// <returns></returns>
        private static SortedDictionary<DomainPattern, DomainConfig> ConvertDomainConfigs(Dictionary<string, DomainConfig> domainConfigs)
        {
            var result = new SortedDictionary<DomainPattern, DomainConfig>();
            foreach (var kv in domainConfigs)
            {
                result.Add(new DomainPattern(kv.Key), kv.Value);
            }
            return result;
        }

        /// <summary>
        /// 是否匹配指定的域名
        /// </summary>
        /// <param name="domain"></param>
        /// <returns></returns>
        public bool IsMatch(string domain)
        {
            return this.TryGetDomainConfig(domain, out _);
        }

        /// <summary>
        /// 尝试获取域名配置
        /// </summary>
        /// <param name="domain"></param>
        /// <param name="value"></param>
        /// <returns></returns>
        public bool TryGetDomainConfig(string domain, [MaybeNullWhen(false)] out DomainConfig value)
        {
            value = this.domainConfigCache.GetOrAdd(domain, GetDomainConfig);
            return value != null;

            DomainConfig? GetDomainConfig(string domain)
            {
                var key = this.domainConfigs.Keys.FirstOrDefault(item => item.IsMatch(domain));
                if (key != null)
                {
                    return this.domainConfigs[key];
                }

                // 智能优选动态纳入的域名（精确匹配）
                if (this.dynamicDomains.TryGetValue(domain, out var dynamic))
                {
                    return dynamic;
                }

                return null;
            }
        }

        /// <summary>
        /// 智能优选动态域名（失败自动纳入，受上限与黑名单约束）
        /// </summary>
        private readonly System.Collections.Concurrent.ConcurrentDictionary<string, DomainConfig> dynamicDomains = new();
        private readonly System.Collections.Concurrent.ConcurrentDictionary<string, int> dynamicFailures = new();
        private readonly System.Collections.Concurrent.ConcurrentDictionary<string, DateTime> dynamicDenied = new();
        private const int DynamicFailureLimit = 3;
        private static readonly TimeSpan DynamicDeniedDuration = TimeSpan.FromHours(24d);

        /// <summary>
        /// 尝试将无法访问的域名自动纳入优选（智能策略）：
        /// 开关开启、未超上限、未拉黑才纳入，防止无限探测消耗流量
        /// </summary>
        public bool TryAddDynamicDomain(string host)
        {
            var options = this.options.CurrentValue;
            if (options.AutoFallback == false)
            {
                return false;
            }

            if (IPAddress.TryParse(host, out _) || host.Contains('.') == false)
            {
                return false;
            }

            if (this.dynamicDenied.TryGetValue(host, out var denied) && denied > DateTime.UtcNow)
            {
                return false;
            }

            if (this.dynamicDomains.ContainsKey(host))
            {
                return true;
            }

            if (this.dynamicDomains.Count >= options.AutoFallbackMaxDomains)
            {
                return false;
            }

            if (this.dynamicDomains.TryAdd(host, new DomainConfig { TlsSni = true }))
            {
                // 清除未匹配缓存，使动态配置立即生效
                this.domainConfigCache.TryRemove(host, out _);
                return true;
            }

            return true;
        }

        /// <summary>
        /// 上报动态域名转发失败：连续多次失败则移除并拉黑 24 小时，避免反复探测
        /// </summary>
        public void ReportDynamicFailure(string host)
        {
            if (this.dynamicDomains.ContainsKey(host) == false)
            {
                return;
            }

            var failures = this.dynamicFailures.AddOrUpdate(host, 1, (_, c) => c + 1);
            if (failures >= DynamicFailureLimit)
            {
                this.dynamicDomains.TryRemove(host, out _);
                this.dynamicFailures.TryRemove(host, out _);
                this.dynamicDenied[host] = DateTime.UtcNow.Add(DynamicDeniedDuration);
                this.domainConfigCache.TryRemove(host, out _);
            }
        }

        /// <summary>
        /// 获取动态优选域名数
        /// </summary>
        public int DynamicDomainCount => this.dynamicDomains.Count;

        /// <summary>
        /// 获取动态优选域名上限（面板展示用）
        /// </summary>
        public int TryGetMaxDomains() => this.options.CurrentValue.AutoFallbackMaxDomains;

        /// <summary>
        /// 获取所有域名表达式
        /// </summary>
        /// <returns></returns>
        public DomainPattern[] GetDomainPatterns()
        {
            return this.domainConfigs.Keys.ToArray();
        }
    }
}
