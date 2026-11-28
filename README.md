# Xray

自用 主要用于解除一些个人认为不合适的限制或者加一些不合适主线的功能

同步主线的时间不定 根据心情 有时候有看起来比较灵车的 commit 可能会暂时不同步 不过全部
上游的 main 分支会由 bot 每天拉到 [upstream](https://github.com/Fangliding/Xray/tree/upstream) 分支 可以在那里观察和上游的差异

这里的 patch 尽可能保持简单好处理 就像我之前坚持的那样 便于 rebase 同步上游 有需要的可以自行使用这里的补丁进行 rebase 或者 cherry-pick 应该不太容易出现冲突 但是为了这个目的要保持 git 整洁所以 force push 是经常的事情

## added

如果证书只填了证书文件路径 没填私钥文件路径文件 自动在同文件夹下扫描匹配的私钥文件 非常不安全 非常好用（我实在懒得把路径复制一遍然后把 fullchain.cer 改成 xxx.key）

## modded

加回 allowInsecure

XHTTP 无需 padding 而且默认也不会加 padding

移除使用 VMESS 等功能时乱七八糟的 deprecated 警告

允许 vsion 和 XHTTP 使用 mux cool （XHTTP 有点小用 但是 vision + mux 不如不开 vision）

QUIC 传输 使用 BBR 拥塞控制 但是伪装删完了（建议去用 UDP Mask）

HTTP 传输 经过大范围重写 只保留了 H2 但是支持了 H2C 详见其 README（大多数时候你都可以用 XHTTP 此处纯保留一个尽可能轻量简明的 HTTP Body 载荷传输）

将内部 Buffer 大小提升到 16384 以匹配 TLS record size 的最大值 我稍微检查了一下应该没有问题 作为比较 V2ray→2048 Xray→8192 SingBox/Meta→32768

取消默认屏蔽内网的 FinalRule

重新加回 VMESS none/zero 以及 Shadowsocks none（顺便 ss none实在不推荐使用，它甚至不检查密码）

允许公网明文 VLESS 和 Trojan

优化了 Linux 服务端的 Freedom 出站在打开大量连接下的内存占用（省的不多 偏玩具 需要客户端往服务端只打了 Mux 一个连接的情况，否则客户端到服务端这部分 RAM 还是用了不少）

VMESS 和 VLESS 就旧嵌套写法兼容恢复

将旧位置的全局 Mux.cool 恢复 并将每个连接允许的最大复用次数提高到协议允许的 65535

## other

上游目前有的的地方已经成为 vibe 游乐场 重灾区有 API（大量为了机场用途而添加的鬼玩意）XHTTP Finalmask 反正无人在意 放弃治疗了 现在 AI 确实强大 这些功能不代表用不了 但是大量没什么大用的功能让本来的屎山越来越糟糕也是没办法的
