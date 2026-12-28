import { describe, expect, it } from 'vitest'
import { summarizeKeyspaceStats } from '../key_count.js'

describe('summarizeKeyspaceStats', () => {
    it('所有主节点响应时汇总各数据库并标记统计完整', () => {
        // 验证集群完整响应时按节点数据库行求和，而不是只取一个节点的 INFO。
        expect(
            summarizeKeyspaceStats({
                nodes: ['10.0.0.1:6379', '10.0.0.2:6379'],
                unavailable: [],
                databases: [
                    { node: '10.0.0.1:6379', db: 0, keys: 40 },
                    { node: '10.0.0.1:6379', db: 2, keys: 5 },
                    { node: '10.0.0.2:6379', db: 0, keys: 60 },
                ],
            }),
        ).toEqual({
            totalKeys: 105,
            availableNodes: 2,
            totalNodes: 2,
            unavailable: [],
            status: 'complete',
        })
    })

    it('部分主节点未响应时返回可达节点下界和节点明细', () => {
        // 验证部分成功不会伪装成完整总数，并保留失联节点以供提示。
        expect(
            summarizeKeyspaceStats({
                nodes: ['10.0.0.1:6379', '10.0.0.2:6379'],
                unavailable: ['10.0.0.3:6379'],
                databases: [
                    { node: '10.0.0.1:6379', db: 0, keys: 40 },
                    { node: '10.0.0.2:6379', db: 0, keys: 60 },
                ],
            }),
        ).toEqual({
            totalKeys: 100,
            availableNodes: 2,
            totalNodes: 3,
            unavailable: ['10.0.0.3:6379'],
            status: 'partial',
        })
    })

    it('没有主节点响应时不把缺失数据显示为零', () => {
        // 验证所有节点都未响应时状态是不可用，避免把未知误报成零键。
        expect(
            summarizeKeyspaceStats({ nodes: [], unavailable: ['10.0.0.1:6379'], databases: [] }),
        ).toEqual({
            totalKeys: 0,
            availableNodes: 0,
            totalNodes: 1,
            unavailable: ['10.0.0.1:6379'],
            status: 'unavailable',
        })
    })
})
