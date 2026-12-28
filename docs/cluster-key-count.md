# Cluster key counts

The status page collects `INFO keyspace` from each cluster master. When every master responds, the key total is the sum of their database counts. Click the key total to inspect per-node and per-database counts.

When a master does not respond, the page shows a lower bound for the responding masters and lists the unavailable addresses. If no master responds, the count is shown as unavailable. The initial connection remains open when a `DBSIZE` probe fails, and the database selector marks its total as unknown.

Automatic key-count refresh is limited to once every 30 seconds. Opening the details or using manual refresh requests a fresh result.

# 集群键数

状态页会从每个集群主节点读取 `INFO keyspace`。所有主节点都响应时，键总数为各节点数据库键数之和。点击键总数可以查看逐节点、逐数据库明细。

主节点未响应时，页面显示可达主节点的键数下界，并列出未响应地址。所有主节点都未响应时，键总数显示为不可用。连接打开阶段的 `DBSIZE` 探测失败不会阻断连接，数据库选择器会将总数标记为未知。

键总数自动刷新最多每 30 秒一次。打开详情或手动刷新会立即重新统计。
