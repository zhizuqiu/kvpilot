import { describe, expect, it } from 'vitest'
import { getSelectedConnectionNames } from '../connection_export.js'

describe('getSelectedConnectionNames', () => {
    it('分组勾选后返回组内全部连接，且保持树中的排列顺序', () => {
        // 验证整组勾选和单条勾选可以合并为稳定的连接名称列表。
        const tree = [
            { key: '/standalone', name: 'standalone', type: 1 },
            {
                key: 'prod/',
                type: 0,
                children: [
                    { key: 'prod/a', name: 'a', type: 1 },
                    { key: 'prod/b', name: 'b', type: 1 },
                ],
            },
            {
                key: 'staging/',
                type: 0,
                children: [{ key: 'staging/c', name: 'c', type: 1 }],
            },
        ]

        expect(getSelectedConnectionNames(tree, ['prod/', 'staging/c'])).toEqual(['a', 'b', 'c'])
    })

    it('未勾选连接时返回空列表', () => {
        // 验证空勾选态不会意外选择全部连接。
        const tree = [{ key: '/standalone', name: 'standalone', type: 1 }]

        expect(getSelectedConnectionNames(tree, [])).toEqual([])
    })
})
