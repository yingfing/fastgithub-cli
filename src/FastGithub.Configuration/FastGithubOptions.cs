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
        /// 内置 DoH 端点默认值（全部直连 IP，多节点互为冗余）
        /// </summary>
        public static readonly string[] DefaultDohEndpoints =
        {
            "https://1.1.1.1/dns-query",        // Cloudflare 主
            "https://1.0.0.1/dns-query",        // Cloudflare 备
            "https://8.8.8.8/dns-query",        // Google 主
            "https://8.8.4.4/dns-query",        // Google 备
            "https://223.5.5.5/dns-query",      // 阿里 AliDNS
            "https://120.53.53.53/dns-query",   // 腾讯 DNSPod
        };

        /// <summary>
        /// DoH 端点列表（面板/配置文件可覆盖；null 或空 = 使用内置 DefaultDohEndpoints）
        /// 注意：配置绑定默认会追加到集合，这里保持 null 由消费方合并默认，避免"默认+配置"重复
        /// </summary>
        public List<string>? DohEndpoints { get; set; }

        /// <summary>
        /// 强制门户：明文 http 请求在客户端未安装证书时全部引导到面板（自检通过后按客户端记忆放行 24h）
        /// </summary>
        public bool CaptivePortal { get; set; } = true;

        /// <summary>
        /// 智能优选：非清单域名无法访问（超时/重置等）时自动纳入优选转发，关闭后维持原行为（404）
        /// </summary>
        public bool AutoFallback { get; set; } = true;

        /// <summary>
        /// 智能优选的动态域名上限，防止无限探测消耗流量
        /// </summary>
        public int AutoFallbackMaxDomains { get; set; } = 10;

        /// <summary>
        /// 代理的域名配置
        /// </summary>
        public Dictionary<string, DomainConfig> DomainConfigs { get; set; } = new();
    }
}
