import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { h } from 'vue'
import { NConfigProvider, NMessageProvider, NTooltip } from 'naive-ui'
import { createI18n } from 'vue-i18n'
import zhCn from '@/langs/zh-cn.json'

const stores = vi.hoisted(() => ({
    browser: {
        isConnected: vi.fn(),
        getServerInfo: vi.fn(),
        getClientList: vi.fn(),
    },
    preferences: { currentLanguage: 'zh-cn' },
    connections: {
        getRefreshInterval: vi.fn(),
        saveRefreshInterval: vi.fn(),
    },
}))
const service = vi.hoisted(() => ({ GetKeyspaceStats: vi.fn(), SaveSnapshot: vi.fn() }))

vi.mock('stores/browser.js', () => ({ default: () => stores.browser }))
vi.mock('stores/preferences.js', () => ({ default: () => stores.preferences }))
vi.mock('stores/connections.js', () => ({ default: () => stores.connections }))
vi.mock('wailsjs/go/services/browserService.js', () => service)
vi.mock('vue-chartjs', () => ({ Line: { template: '<div />' } }))
vi.mock('@/components/content_value/ContentDeployTopology.vue', () => ({ default: { template: '<div />' } }))

import ContentServerStatus from '@/components/content_value/ContentServerStatus.vue'

const info = {
    Server: { redis_mode: 'cluster', uptime_in_seconds: '120' },
    Clients: { connected_clients: '4' },
    Stats: { instantaneous_ops_per_sec: '5', instantaneous_input_kbps: '1', instantaneous_output_kbps: '2' },
    Memory: { used_memory: '1024' },
    Keyspace: { db0: 'keys=20,expires=0,avg_ttl=0' },
}

const keyspaceStats = {
    success: true,
    data: {
        nodes: ['10.0.0.1:6379', '10.0.0.2:6379'],
        unavailable: ['10.0.0.3:6379'],
        databases: [
            { node: '10.0.0.1:6379', db: 0, keys: 40 },
            { node: '10.0.0.2:6379', db: 0, keys: 60 },
        ],
    },
}

const mountStatus = async () => {
    const i18n = createI18n({ legacy: false, locale: 'zh-cn', messages: { 'zh-cn': zhCn } })
    const wrapper = mount(
        {
            render: () =>
                h(NConfigProvider, null, () =>
                    h(NMessageProvider, null, () => h(ContentServerStatus, { server: 'cluster-test' })),
                ),
        },
        { global: { plugins: [i18n] } },
    )
    await flushPromises()
    return wrapper
}

describe('ContentServerStatus', () => {
    beforeEach(() => {
        vi.clearAllMocks()
        stores.browser.isConnected.mockReturnValue(true)
        stores.browser.getServerInfo.mockResolvedValue(info)
        stores.browser.getClientList.mockResolvedValue([])
        stores.connections.getRefreshInterval.mockReturnValue(-1)
        stores.connections.saveRefreshInterval.mockResolvedValue({ success: true })
        service.GetKeyspaceStats.mockResolvedValue(keyspaceStats)
    })

    it('集群总数显示可达主节点下界和未响应节点数', async () => {
        // 验证状态页使用全节点统计，并在部分主节点无响应时显示下界。
        const wrapper = await mountStatus()

        expect(service.GetKeyspaceStats).toHaveBeenCalledWith('cluster-test', 0)
        expect(wrapper.text()).toContain('≥')
        expect(wrapper.text()).toContain('100')
        expect(wrapper.find('[aria-label="1 个节点未响应"]').exists()).toBe(true)
        const detailsTooltip = wrapper.findAllComponents(NTooltip).find((tooltip) => tooltip.props('width') === 520)
        const clientsTooltip = wrapper.findAllComponents(NTooltip).find((tooltip) => tooltip.props('width') === '70vw')
        expect(detailsTooltip?.props('raw')).toBe(true)
        expect(detailsTooltip?.props('themeOverrides')?.peers?.Popover?.boxShadow).toBe('none')
        expect(clientsTooltip?.props('raw')).toBe(true)
        expect(clientsTooltip?.props('themeOverrides')?.peers?.Popover?.boxShadow).toBe('none')

        wrapper.unmount()
    })

    it('点击键总数详情按钮会刷新节点数据库明细', async () => {
        // 验证详情入口像已连接客户端一样可点击，并触发按节点的键空间刷新。
        const wrapper = await mountStatus()
        const detailsButton = wrapper.find('button[aria-label="键总数"]')

        expect(detailsButton.exists()).toBe(true)
        await detailsButton.trigger('click')
        await flushPromises()

        expect(service.GetKeyspaceStats).toHaveBeenCalledTimes(2)
        wrapper.unmount()
    })

    it('详情刷新失败时保留上次数值并标记为过期结果', async () => {
        // 验证详情刷新失败不会把已有统计清零，也不会继续把旧值标成最新。
        service.GetKeyspaceStats
            .mockResolvedValueOnce(keyspaceStats)
            .mockResolvedValueOnce({ success: false, msg: 'node timeout' })
        const wrapper = await mountStatus()

        await wrapper.find('button[aria-label="键总数"]').trigger('click')
        await flushPromises()

        expect(wrapper.text()).toContain('100')
        expect(wrapper.find('[aria-label="更新失败，当前显示上次成功结果"]').exists()).toBe(true)
        wrapper.unmount()
    })
})
