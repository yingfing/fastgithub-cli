using FastGithub.Configuration;
using System;
using System.Collections.Concurrent;
using System.Net;
using System.Threading.Tasks;

namespace FastGithub.HttpServer.HttpMiddlewares
{
    /// <summary>
    /// 强制门户状态：记录已通过证书自检的客户端（按 IP，24 小时有效）
    /// </summary>
    sealed class CaptivePortalState
    {
        private readonly ConcurrentDictionary<IPAddress, DateTime> certOkClients = new();

        /// <summary>
        /// 是否需要门户引导（HTTPS 隧道劫持判定）
        /// </summary>
        public bool ShouldIntercept(FastGithubOptions options, FastGithubConfig config, string? host, IPAddress remoteIp)
        {
            if (options.CaptivePortal == false || string.IsNullOrEmpty(host))
            {
                return false;
            }

            // 本机与面板地址不劫持
            if (host == "localhost" || (IPAddress.TryParse(host, out var ip) && IPAddress.IsLoopback(ip)))
            {
                return false;
            }

            // 加速清单内的域名正常走反代，不劫持
            if (config.IsMatch(host))
            {
                return false;
            }

            // 已通过证书自检的客户端放行
            if (this.certOkClients.TryGetValue(remoteIp, out var expire) && expire > DateTime.UtcNow)
            {
                return false;
            }

            return true;
        }

        /// <summary>
        /// 标记客户端证书自检通过
        /// </summary>
        public void MarkOk(IPAddress remoteIp)
        {
            this.certOkClients[remoteIp] = DateTime.UtcNow.AddHours(24d);
        }

        /// <summary>
        /// 标记客户端证书自检失败
        /// </summary>
        public void MarkFail(IPAddress remoteIp)
        {
            this.certOkClients.TryRemove(remoteIp, out var _);
        }
    }
}
