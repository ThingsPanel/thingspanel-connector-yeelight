# Yeelight local lamp read-only connector 1.0.0
Free user-acquisition plugin. Uses authorized native TCP port 55443 with JSON get_prop and CRLF framing, follows manufacturer [Yeelight Inter-Operation Specification](https://www.yeelight.com/download/Yeelight_Inter-Operation_Spec.pdf). Owner must already enable LAN control; no multicast discovery, no auth changes, no writes or commands. Not Xiaomi-cloud or Bluetooth.
## Configuration
Tenant specifies `base_url` e.g. yeelight://192.0.2.10; port fixed 55443. Operator configures YEELIGHT_ALLOWED_CIDRS for authorized local devices. No arbitrary TCP endpoints, redirects, broad allowlists, link-local or multicast. No encryption/auth in this native protocol: trusted isolated network only, never public Internet; separate tenant network isolation required. One endpoint/physical lamp, fixed reservation; DHCP address change requires re-discovery/rebind. The protocol's actual hardware ID is available from SSDP discovery, not get_prop, so this implementation explicitly uses endpoint identity. Do not use shared IP or reuse addresses across lamps without rebind.
## Readings
on bool, brightness_pct 1..100, optional color_temperature_k (1700..6500), RGB packed integer, observed_at receive time. Unsupported optional fields omitted; failed replies mark offline. No fabricated values.
## Install
Follow official Kit service-go install guide. Candidate manifest/catalog example are not signed. Use verified actual release image digest and per-architecture image IDs. Admin injects managed runtime token, platform URL and MQTT broker and authorized CIDR; tenant sets known device LAN address. Health /health :9001. SDK v1.1.0 discovery and device binding. No production deployment, full platform v1.4.10 or real hardware verification claimed.

## 1.0.1 安装兼容候选（尚未正式发布）

使用固定局域网IP或固定DHCP地址；仅原生启用LAN的Yeelight；TCP 55443。地址改变需重新发现和绑定，不把IP重新分配后视为旧设备。填写 yeelight://设备IP。 管理员设置 `YEELIGHT_ALLOWED_CIDRS` ，只列经授权设备的IP/32，多设备逗号间隔，不允许管理网段或跨租户共用凭据。安装后从服务接入发现、绑定，确认设备身份及字段，断开应显示不可用而非虚构0。仅监测，不写。实际1.0.0已批准镜像在官方v121 Agent隔离实验中两架构通过： [CI 53037945151](https://github.com/ThingsPanel/thingspanel-installer/actions/runs/53037945151)，作业164230078937 / 164230078828；原Agent以65534:65534运行，准确读取零/false，未授权目标不发请求，坏帧拒绝、恢复同身份、撤销停止。不是实机或官方签名发布。新候选仅将Docker默认UID/GID对齐65534:65534、补真实安装配置声明及版本元数据，必须在新制品生成后再次核验摘要和安装。官方签名目录旧行不能移除。
