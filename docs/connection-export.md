# Connection export

Use **More → Export Connections** in the connection sidebar to open the selection panel. Select a whole group or individual connections, then choose **Export Selected Connections**. The exported ZIP keeps selected connections in their original group structure.

The archive contains saved connection credentials. Store it securely. Importing an archive replaces all locally saved connections, so importing a partial export removes connections that are not present in that archive.

SSH private keys and TLS certificate files are not included. Their configured file paths are retained and may need to be updated on another computer.

# 连接导出

在连接侧栏打开“更多 → 导出连接”，勾选整个分组或单个连接，再点“导出所选连接”。导出的 ZIP 会保留所选连接原有的分组结构。

压缩包包含已保存的连接凭据，请妥善保管。导入压缩包会替换本地全部连接配置，因此导入部分导出文件时，压缩包中没有的连接会从本地配置中移除。

SSH 私钥和 TLS 证书文件不会被打包，只保留配置中的文件路径。换到其他电脑后，可能需要重新设置这些路径。
