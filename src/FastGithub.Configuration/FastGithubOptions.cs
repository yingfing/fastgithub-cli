using System;
using System.Collections.Generic;
using System.Net;

namespace FastGithub.Configuration
{
    /// <summary>
    /// FastGithub的配置
    /// </summary>
    public class FastGithubOptions
    {
        /// <summary>
        /// http代理端口
        /// </summary>
        public int HttpProxyPort { get; set; } = 38457;

        /// <summary>
        /// http代理的监听地址
        /// localhost仅本机访问；0.0.0.0监听所有网卡，允许局域网其它设备连接；也可指定本机网卡的具体ip
        /// </summary>
        public string ListenAddress { get; set; } = "localhost";

        /// <summary>
        /// dns服务的监听地址
        /// localhost仅本机使用；0.0.0.0监听所有网卡，允许局域网其它设备将dns指向本机；也可指定本机网卡的具体ip
        /// </summary>
        public string DnsListenAddress { get; set; } = "localhost";

        /// <summary>
        /// dns服务的监听端口，仅当DnsListenAddress不是localhost时生效
        /// </summary>
        public int DnsListenPort { get; set; } = 53;

        /// <summary>
        /// 回退的dns
        /// </summary>
        public IPEndPoint[] FallbackDns { get; set; } = Array.Empty<IPEndPoint>();

        /// <summary>
        /// dns 解析模式：dnscrypt（默认，内置 dnscrypt-proxy）；doh（Cloudflare DoH 优先，失败回退 dnscrypt/fallback）
        /// </summary>
        public string DnsMode { get; set; } = "dnscrypt";

        /// <summary>
        /// DoH 端点（直连 ip，避免域名解析死锁）
        /// </summary>
        public string DohEndpoint { get; set; } = "https://1.1.1.1/dns-query";

        /// <summary>
        /// 代理的域名配置
        /// </summary>
        public Dictionary<string, DomainConfig> DomainConfigs { get; set; } = new();
    }
}
