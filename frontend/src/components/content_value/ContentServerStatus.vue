<script setup>
import {
    cloneDeep,
    flatMap,
    get,
    isEmpty,
    map,
    random,
    slice,
} from 'lodash'
import { computed, h, onMounted, onUnmounted, reactive, ref, shallowRef, toRaw, watch } from 'vue'
import IconButton from '@/components/common/IconButton.vue'
import Filter from '@/components/icons/Filter.vue'
import Refresh from '@/components/icons/Refresh.vue'
import useBrowserStore from 'stores/browser.js'
import { timeout } from '@/utils/promise.js'
import AutoRefreshForm from '@/components/common/AutoRefreshForm.vue'
import { NButton, NIcon, NSpace, useThemeVars } from 'naive-ui'
import { Line } from 'vue-chartjs'
import dayjs from 'dayjs'
import { convertBytes, formatBytes } from '@/utils/byte_convert.js'
import usePreferencesStore from 'stores/preferences.js'
import { useI18n } from 'vue-i18n'
import useConnectionStore from 'stores/connections.js'
import ContentDeployTopology from '@/components/content_value/ContentDeployTopology.vue'
import { toHumanReadable } from '@/utils/date.js'
import { GetKeyspaceStats, SaveSnapshot } from 'wailsjs/go/services/browserService.js'
import { summarizeKeyspaceStats } from '@/utils/key_count.js'

const props = defineProps({
    server: String,
    pause: Boolean,
})

const browserStore = useBrowserStore()
const prefStore = usePreferencesStore()
const connectionStore = useConnectionStore()
const i18n = useI18n()
const themeVars = useThemeVars()
const tooltipContentStyle = computed(() => ({
    backgroundColor: themeVars.value.tableColor,
    border: 'none',
    boxShadow: 'none',
    padding: '8px',
}))
const keyspaceTooltipContentStyle = computed(() => ({
    ...tooltipContentStyle.value,
    maxWidth: 'calc(100vw - 24px)',
}))
const tooltipThemeOverrides = { peers: { Popover: { boxShadow: 'none' } } }
const serverInfo = ref({})
const keyspaceInfo = reactive({
    nodes: [],
    databases: [],
    unavailable: [],
    loaded: false,
    loading: false,
    error: '',
    lastAttemptAt: 0,
})
const pageState = reactive({
    autoRefresh: false,
    refreshInterval: 5,
    loading: false, // loading status for refresh
    autoLoading: false, // loading status for auto refresh
})

// 外层刷新令牌：手动刷新与自动刷新都会递增，用于驱动子页签（如部署拓扑）一起刷新
const topologyToken = ref(0)
const statusHistory = 5
const keyspaceRefreshInterval = 30_000

/**
 *
 * @param origin
 * @param {string[]} [labels]
 * @param {number[][]} [datalist]
 * @return {unknown}
 */
const generateData = (origin, labels, datalist) => {
    let ret = toRaw(origin)
    ret.labels = labels || ret.labels
    if (datalist && datalist.length > 0) {
        for (let i = 0; i < datalist.length; i++) {
            ret.datasets[i].data = datalist[i]
        }
    }
    return cloneDeep(ret)
}

/**
 * refresh server status info
 * @param {boolean} [force] force refresh will show loading indicator
 * @returns {Promise<void>}
 */
const refreshInfo = async (force) => {
    if (force) {
        pageState.loading = true
    } else {
        pageState.autoLoading = true
    }
    if (!isEmpty(props.server) && browserStore.isConnected(props.server)) {
        try {
            const info = await browserStore.getServerInfo(props.server, true)
            if (!isEmpty(info)) {
                serverInfo.value = info
                _updateChart(info)
            }
            if (!isEmpty(serverInfo.value)) {
                await refreshKeyspaceInfo(force)
            }
        } finally {
            pageState.loading = false
            pageState.autoLoading = false
            topologyToken.value++
        }
    }
}

const refreshKeyspaceInfo = async (force = false) => {
    if (keyspaceInfo.loading) {
        return
    }
    const now = Date.now()
    if (!force && keyspaceInfo.lastAttemptAt > 0 && now - keyspaceInfo.lastAttemptAt < keyspaceRefreshInterval) {
        return
    }

    keyspaceInfo.loading = true
    keyspaceInfo.lastAttemptAt = now
    try {
        const { success, data, msg } = await GetKeyspaceStats(props.server, 0)
        if (!success) {
            keyspaceInfo.error = msg || i18n.t('keyspace.load_fail')
            return
        }

        const summary = summarizeKeyspaceStats(data)
        keyspaceInfo.nodes = Array.isArray(data?.nodes) ? data.nodes : []
        keyspaceInfo.databases = Array.isArray(data?.databases) ? data.databases : []
        keyspaceInfo.unavailable = summary.unavailable
        keyspaceInfo.loaded = true
        keyspaceInfo.error = ''
    } catch (error) {
        keyspaceInfo.error = error?.message || i18n.t('keyspace.load_fail')
    } finally {
        keyspaceInfo.loading = false
    }
}

const _updateChart = (info) => {
    let timeLabels = toRaw(cmdRate.value.labels)
    timeLabels = timeLabels.concat(dayjs().format('HH:mm:ss'))
    timeLabels = slice(timeLabels, Math.max(0, timeLabels.length - statusHistory))

    // commands per seconds
    {
        let dataset = toRaw(cmdRate.value.datasets[0].data)
        const cmd = parseInt(get(info, 'Stats.instantaneous_ops_per_sec', '0'))
        dataset = dataset.concat(cmd)
        dataset = slice(dataset, Math.max(0, dataset.length - statusHistory))
        cmdRate.value = generateData(cmdRate.value, timeLabels, [dataset])
    }

    // connected clients
    {
        let dataset = toRaw(connectedClients.value.datasets[0].data)
        const count = parseInt(get(info, 'Clients.connected_clients', '0'))
        dataset = dataset.concat(count)
        dataset = slice(dataset, Math.max(0, dataset.length - statusHistory))
        connectedClients.value = generateData(connectedClients.value, timeLabels, [dataset])
    }

    // memory usage
    {
        let dataset = toRaw(memoryUsage.value.datasets[0].data)
        let size = parseInt(get(info, 'Memory.used_memory', '0'))
        dataset = dataset.concat(size)
        dataset = slice(dataset, Math.max(0, dataset.length - statusHistory))
        memoryUsage.value = generateData(memoryUsage.value, timeLabels, [dataset])
    }

    // network input/output rate
    {
        let dataset1 = toRaw(networkRate.value.datasets[0].data)
        const input = parseInt(get(info, 'Stats.instantaneous_input_kbps', '0'))
        dataset1 = dataset1.concat(input)
        dataset1 = slice(dataset1, Math.max(0, dataset1.length - statusHistory))

        let dataset2 = toRaw(networkRate.value.datasets[1].data)
        const output = parseInt(get(info, 'Stats.instantaneous_output_kbps', '0'))
        dataset2 = dataset2.concat(output)
        dataset2 = slice(dataset2, Math.max(0, dataset2.length - statusHistory))
        networkRate.value = generateData(networkRate.value, timeLabels, [dataset1, dataset2])
    }
}

/**
 * for mock activity data only
 * @private
 */
const _mockChart = () => {
    const timeLabels = []
    for (let i = 0; i < 5; i++) {
        timeLabels.push(dayjs().add(5, 'seconds').format('HH:mm:ss'))
    }

    // commands per seconds
    {
        const dataset = []
        for (let i = 0; i < 5; i++) {
            dataset.push(random(10, 200))
        }
        cmdRate.value = generateData(cmdRate.value, timeLabels, [dataset])
    }

    // connected clients
    {
        const dataset = []
        for (let i = 0; i < 5; i++) {
            dataset.push(random(10, 20))
        }
        connectedClients.value = generateData(connectedClients.value, timeLabels, [dataset])
    }

    // memory usage
    {
        const dataset = []
        for (let i = 0; i < 5; i++) {
            dataset.push(random(120 * 1024 * 1024, 200 * 1024 * 1024))
        }
        memoryUsage.value = generateData(memoryUsage.value, timeLabels, [dataset])
    }

    // network input/output rate
    {
        const dataset1 = []
        for (let i = 0; i < 5; i++) {
            dataset1.push(random(100, 1500))
        }

        const dataset2 = []
        for (let i = 0; i < 5; i++) {
            dataset2.push(random(200, 3000))
        }

        networkRate.value = generateData(networkRate.value, timeLabels, [dataset1, dataset2])
    }
}

const isLoading = computed(() => {
    return pageState.loading || pageState.autoLoading
})

const startAutoRefresh = async () => {
    // connectionStore.getRefreshInterval()
    let lastExec = Date.now()
    do {
        if (!pageState.autoRefresh) {
            break
        }
        await timeout(100)
        if (
            props.pause ||
            pageState.loading ||
            pageState.autoLoading ||
            Date.now() - lastExec < pageState.refreshInterval * 1000
        ) {
            continue
        }
        lastExec = Date.now()
        await refreshInfo()
    } while (true)
    stopAutoRefresh()
}

const stopAutoRefresh = () => {
    pageState.autoRefresh = false
}

const onToggleRefresh = (on) => {
    if (on) {
        // 开启自动刷新时停留在当前页签：用户往往正在看拓扑/状态信息，
        // 强制跳回"活动状态"会打断阅读
        connectionStore.saveRefreshInterval(props.server, pageState.refreshInterval || 5)
        startAutoRefresh()
    } else {
        connectionStore.saveRefreshInterval(props.server, -1)
        stopAutoRefresh()
    }
}

onMounted(() => {
    const interval = connectionStore.getRefreshInterval(props.server)
    if (interval >= 0) {
        pageState.autoRefresh = true
        pageState.refreshInterval = interval === 0 ? 5 : interval
        onToggleRefresh(true)
    } else {
        setTimeout(refreshInfo, 3000)
        // setTimeout(_mockChart, 1000)
    }
    refreshInfo()
})

onUnmounted(() => {
    stopAutoRefresh()
})

const valkeyVersion = computed(() => {
    return get(serverInfo.value, 'Server.valkey_version', '')
})

const redisVersion = computed(() => {
    return get(serverInfo.value, 'Server.redis_version', '')
})

const redisMode = computed(() => {
    return get(serverInfo.value, 'Server.redis_mode', '')
})

const role = computed(() => {
    return get(serverInfo.value, 'Replication.role', '')
})

const timeUnit = ['common.unit_minute', 'common.unit_hour', 'common.unit_day']
const uptime = computed(() => {
    let seconds = parseInt(get(serverInfo.value, 'Server.uptime_in_seconds', '0'))
    seconds /= 60
    if (seconds < 60) {
        // minutes
        return { value: Math.floor(seconds), unit: timeUnit[0] }
    }
    seconds /= 60
    if (seconds < 60) {
        // hours
        return { value: Math.floor(seconds), unit: timeUnit[1] }
    }
    return { value: Math.floor(seconds / 24), unit: timeUnit[2] }
})

const usedMemory = computed(() => {
    let size = parseInt(get(serverInfo.value, 'Memory.used_memory', '0'))
    const { value, unit } = convertBytes(size)
    return [value, unit]
})

const keyspaceSummary = computed(() => summarizeKeyspaceStats(keyspaceInfo))
const totalKeys = computed(() => {
    if (!keyspaceInfo.loaded || keyspaceSummary.value.status === 'unavailable' || keyspaceSummary.value.status === 'unknown') {
        return '—'
    }
    return keyspaceSummary.value.totalKeys
})
const partialKeyCount = computed(() => keyspaceSummary.value.status === 'partial')
const keyspaceWarningText = computed(() => {
    if (keyspaceInfo.error) {
        return i18n.t(keyspaceInfo.loaded ? 'keyspace.stale' : 'keyspace.load_fail')
    }
    if (keyspaceInfo.loaded && keyspaceSummary.value.status === 'partial') {
        return i18n.t('keyspace.unavailable', { n: keyspaceInfo.unavailable.length })
    }
    if (keyspaceInfo.loaded && keyspaceSummary.value.status === 'unavailable') {
        return i18n.t('keyspace.unavailable', { n: keyspaceInfo.unavailable.length })
    }
    if (keyspaceInfo.loaded && keyspaceSummary.value.status === 'unknown') {
        return i18n.t('keyspace.load_fail')
    }
    return ''
})
const keyspaceDetailRows = computed(() => {
    const rows = []
    for (const node of keyspaceInfo.nodes) {
        const databases = keyspaceInfo.databases.filter((row) => row.node === node)
        if (databases.length === 0) {
            rows.push({ node, db: '—', keys: 0 })
            continue
        }
        rows.push(...databases)
    }
    for (const node of keyspaceInfo.unavailable) {
        rows.push({ node, db: '—', keys: null, unavailable: true })
    }
    return rows
})
const keyspaceColumns = computed(() => [
    {
        title: () => i18n.t('keyspace.col_node'),
        key: 'node',
        width: 190,
        ellipsis: { tooltip: true },
    },
    {
        title: () => i18n.t('keyspace.col_db'),
        key: 'db',
        width: 70,
    },
    {
        title: () => i18n.t('keyspace.col_keys'),
        key: 'keys',
        width: 110,
        align: 'right',
        render: (row) => (row.unavailable ? '—' : row.keys),
    },
])

const onShowKeyspace = (show) => {
    if (show) {
        refreshKeyspaceInfo(true)
    }
}

const tabVal = ref('activity')
const infoFilter = reactive({
    keyword: '',
    group: 'CPU',
})

const info = computed(() => {
    if (!isEmpty(infoFilter.group)) {
        const val = serverInfo.value[infoFilter.group]
        if (!isEmpty(val)) {
            return map(val, (v, k) => ({
                key: k,
                value: v,
            }))
        }
    }

    return flatMap(serverInfo.value, (value, key) => {
        return map(value, (v, k) => ({
            group: key,
            key: k,
            value: v,
        }))
    })
})

const onFilterGroup = (group) => {
    if (group === infoFilter.group) {
        infoFilter.group = ''
    } else {
        infoFilter.group = group
    }
}

watch(
    () => prefStore.currentLanguage,
    () => {
        // force update labels of charts
        cmdRate.value.datasets[0].label = i18n.t('status.act_cmd')
        cmdRate.value = generateData(cmdRate.value)
        connectedClients.value.datasets[0].label = i18n.t('status.connected_clients')
        connectedClients.value = generateData(connectedClients.value)
        memoryUsage.value.datasets[0].label = i18n.t('status.memory_used')
        memoryUsage.value = generateData(memoryUsage.value)
        networkRate.value.datasets[0].label = i18n.t('status.act_network_input')
        networkRate.value.datasets[1].label = i18n.t('status.act_network_output')
        networkRate.value = generateData(networkRate.value)
    },
)

const chartBGColor = [
    'rgba(255, 99, 132, 0.2)',
    'rgba(255, 159, 64, 0.2)',
    'rgba(153, 102, 255, 0.2)',
    'rgba(75, 192, 192, 0.2)',
    'rgba(54, 162, 235, 0.2)',
]

const chartBorderColor = [
    'rgb(255, 99, 132)',
    'rgb(255, 159, 64)',
    'rgb(153, 102, 255)',
    'rgb(75, 192, 192)',
    'rgb(54, 162, 235)',
]

const cmdRate = shallowRef({
    labels: [],
    datasets: [
        {
            label: i18n.t('status.act_cmd'),
            data: [],
            fill: true,
            backgroundColor: chartBGColor[0],
            borderColor: chartBorderColor[0],
            tension: 0.4,
        },
    ],
})

const connectedClients = shallowRef({
    labels: [],
    datasets: [
        {
            label: i18n.t('status.connected_clients'),
            data: [],
            fill: true,
            backgroundColor: chartBGColor[1],
            borderColor: chartBorderColor[1],
            tension: 0.4,
        },
    ],
})

const memoryUsage = shallowRef({
    labels: [],
    datasets: [
        {
            label: i18n.t('status.memory_used'),
            data: [],
            fill: true,
            backgroundColor: chartBGColor[2],
            borderColor: chartBorderColor[2],
            tension: 0.4,
        },
    ],
})

const networkRate = shallowRef({
    labels: [],
    datasets: [
        {
            label: i18n.t('status.act_network_input'),
            data: [],
            fill: true,
            backgroundColor: chartBGColor[3],
            borderColor: chartBorderColor[3],
            tension: 0.4,
        },
        {
            label: i18n.t('status.act_network_output'),
            data: [],
            fill: true,
            backgroundColor: chartBGColor[4],
            borderColor: chartBorderColor[4],
            tension: 0.4,
        },
    ],
})

const chartOption = computed(() => {
    return {
        animation: false,
        responsive: true,
        maintainAspectRatio: false,
        events: [],
        scales: {
            x: {
                grid: {
                    color: themeVars.value.borderColor,
                },
                ticks: {
                    color: themeVars.value.textColor3,
                },
            },
            y: {
                beginAtZero: true,
                stepSize: 1024,
                suggestedMin: 0,
                grid: {
                    color: themeVars.value.borderColor,
                },
                ticks: {
                    color: themeVars.value.textColor3,
                    precision: 0,
                },
            },
        },
        plugins: {
            legend: {
                labels: {
                    color: themeVars.value.textColor2,
                },
            },
        },
    }
})

const byteChartOption = computed(() => {
    return {
        animation: false,
        responsive: true,
        maintainAspectRatio: false,
        events: [],
        scales: {
            x: {
                grid: {
                    color: themeVars.value.borderColor,
                },
                ticks: {
                    color: themeVars.value.textColor3,
                },
            },
            y: {
                beginAtZero: true,
                stepSize: 1024,
                suggestedMin: 0,
                grid: {
                    color: themeVars.value.borderColor,
                },
                ticks: {
                    color: themeVars.value.textColor3,
                    precision: 0,
                    // format display y axios tag
                    callback: function (value, index, values) {
                        return formatBytes(value, 1)
                    },
                },
            },
        },
        plugins: {
            legend: {
                labels: {
                    color: themeVars.value.textColor2,
                },
            },
        },
    }
})

const savingSnapshot = ref(false)
const saveSnapshot = () => {
    if (savingSnapshot.value) return
    $dialog.warning(i18n.t('status.snapshot_confirm'), async () => {
        savingSnapshot.value = true
        try {
            const { success, data, msg } = await SaveSnapshot(props.server)
            if (!success) {
                $message.error(msg || i18n.t('status.snapshot_fail'))
                return
            }
            const saved = data?.saved || 0
            const failed = data?.failed || 0
            if (failed > 0) {
                const first = (data?.nodes || []).find((node) => node.status !== 'ok')
                $message.warning(
                    i18n.t('status.snapshot_partial', { ok: saved, total: saved + failed, msg: first?.msg || '' })
                )
            } else {
                $message.success(i18n.t('status.snapshot_done', { n: saved }))
            }
        } finally {
            savingSnapshot.value = false
        }
    })
}

const clientInfo = reactive({
    loading: false,
    content: [],
})
const onShowClients = async (show) => {
    if (show) {
        try {
            clientInfo.loading = true
            clientInfo.content = await browserStore.getClientList(props.server)
        } finally {
            clientInfo.loading = false
        }
    }
}

const clientTableColumns = computed(() => {
    return [
        {
            key: 'title',
            title: () => {
                return h(NSpace, { wrap: false, wrapItem: false, justify: 'center' }, () => [
                    h('span', { style: { fontWeight: '550', fontSize: '15px' } }, i18n.t('status.client.title')),
                    h(IconButton, {
                        icon: Refresh,
                        size: 16,
                        onClick: () => onShowClients(true),
                    }),
                ])
            },
            align: 'center',
            titleAlign: 'center',
            children: [
                {
                    key: 'no',
                    title: '#',
                    width: 60,
                    align: 'center',
                    titleAlign: 'center',
                    render: (row, index) => {
                        return index + 1
                    },
                },
                {
                    key: 'addr',
                    title: () => i18n.t('status.client.addr'),
                    sorter: 'default',
                    align: 'center',
                    titleAlign: 'center',
                },
                {
                    key: 'db',
                    title: () => i18n.t('status.client.db'),
                    align: 'center',
                    titleAlign: 'center',
                },
                {
                    key: 'age',
                    title: () => i18n.t('status.client.age'),
                    sorter: (row1, row2) => row1.age - row2.age,
                    defaultSortOrder: 'descend',
                    align: 'center',
                    titleAlign: 'center',
                    render: ({ age }, index) => {
                        return toHumanReadable(age)
                    },
                },
                {
                    key: 'idle',
                    title: () => i18n.t('status.client.idle'),
                    sorter: (row1, row2) => row1.idle - row2.idle,
                    align: 'center',
                    titleAlign: 'center',
                    render: ({ idle }, index) => {
                        return toHumanReadable(idle)
                    },
                },
            ],
        },
    ]
})
</script>

<template>
    <n-space :size="5" :wrap-item="false" style="padding: 5px; box-sizing: border-box; height: 100%" vertical>
        <n-card embedded>
            <template #header>
                <n-space :wrap-item="false" align="center" inline size="small">
                    {{ props.server }}
                    <n-tooltip v-if="valkeyVersion">
                        Valkey Version
                        <template #trigger>
                            <n-tag size="small" type="primary">v{{ valkeyVersion }}</n-tag>
                        </template>
                    </n-tooltip>
                    <n-tooltip v-else-if="redisVersion">
                        Redis Version
                        <template #trigger>
                            <n-tag size="small" type="primary">v{{ redisVersion }}</n-tag>
                        </template>
                    </n-tooltip>
                    <n-tooltip v-if="redisMode">
                        Mode
                        <template #trigger>
                            <n-tag size="small" type="primary">{{ redisMode }}</n-tag>
                        </template>
                    </n-tooltip>
                    <n-tooltip v-if="role">
                        Role
                        <template #trigger>
                            <n-tag size="small" type="primary">{{ role }}</n-tag>
                        </template>
                    </n-tooltip>
                </n-space>
            </template>
            <template #header-extra>
                <n-space :size="8" align="center">
                <n-button :loading="savingSnapshot" size="small" secondary @click="saveSnapshot">
                    {{ $t('status.snapshot') }}
                </n-button>
                <n-popover keep-alive-on-hover placement="bottom-end" trigger="hover">
                    <template #trigger>
                        <n-button
                            :loading="pageState.loading"
                            :type="pageState.autoRefresh || isLoading ? 'primary' : 'default'"
                            circle
                            size="small"
                            tertiary
                            @click="refreshInfo(true)">
                            <template #icon>
                                <n-icon :size="props.size">
                                    <!-- 只在真正拉取时旋转；自动刷新开启时用主色常亮表示状态，
                                         否则图标一直转会被误认为卡在加载中 -->
                                    <refresh
                                        :class="{ 'auto-rotate': isLoading }"
                                        :color="pageState.autoRefresh ? themeVars.primaryColor : undefined"
                                        :stroke-width="pageState.autoRefresh ? 6 : 3" />
                                </n-icon>
                            </template>
                        </n-button>
                    </template>
                    <auto-refresh-form
                        v-model:interval="pageState.refreshInterval"
                        v-model:on="pageState.autoRefresh"
                        :default-value="5"
                        :loading="pageState.autoLoading"
                        @toggle="onToggleRefresh" />
                </n-popover>
                </n-space>
            </template>
            <n-grid style="min-width: 500px" x-gap="5">
                <n-gi :span="6">
                    <n-statistic :label="$t('status.uptime')" :value="uptime.value">
                        <template #suffix>{{ $t(uptime.unit) }}</template>
                    </n-statistic>
                </n-gi>
                <n-gi :span="6">
                    <n-statistic
                        :label="$t('status.connected_clients')"
                        :value="get(serverInfo, 'Clients.connected_clients', '0')">
                        <template #suffix>
                            <n-tooltip
                                :content-style="tooltipContentStyle"
                                :theme-overrides="tooltipThemeOverrides"
                                trigger="click"
                                width="70vw"
                                raw
                                @update-show="onShowClients">
                                <template #trigger>
                                    <n-button :bordered="false" size="small">&LowerRightArrow;</n-button>
                                </template>
                                <n-data-table
                                    :columns="clientTableColumns"
                                    :data="clientInfo.content"
                                    :loading="clientInfo.loading"
                                    :single-column="false"
                                    :single-line="false"
                                    max-height="50vh"
                                    size="small"
                                    striped />
                            </n-tooltip>
                        </template>
                    </n-statistic>
                </n-gi>
                <n-gi :span="6">
                    <n-statistic :value="totalKeys">
                        <template #label>
                            {{ $t('status.total_keys') }}
                        </template>
                        <template #prefix>
                            <span v-if="partialKeyCount">≥</span>
                        </template>
                        <template #suffix>
                            <n-space
                                :size="4"
                                align="center"
                                :wrap="false"
                                :wrap-item="false"
                                class="key-count-actions"
                                inline>
                                <n-tooltip v-if="keyspaceWarningText" trigger="hover">
                                    <template #trigger>
                                        <n-tag
                                            :aria-label="keyspaceWarningText"
                                            :bordered="false"
                                            size="small"
                                            type="warning">
                                            !
                                        </n-tag>
                                    </template>
                                    {{ keyspaceWarningText }}
                                </n-tooltip>
                                <n-tooltip
                                    :content-style="keyspaceTooltipContentStyle"
                                    :theme-overrides="tooltipThemeOverrides"
                                    raw
                                    trigger="click"
                                    placement="bottom-end"
                                    :width="520"
                                    @update-show="onShowKeyspace">
                                    <template #trigger>
                                        <n-button
                                            :aria-label="$t('status.total_keys')"
                                            :bordered="false"
                                            class="key-count-details"
                                            size="small">
                                            &LowerRightArrow;
                                        </n-button>
                                    </template>
                                    <n-space vertical :size="8">
                                        <n-space align="center" justify="center" :size="8">
                                            <n-text strong>{{ $t('keyspace.title') }}</n-text>
                                            <n-button
                                                :aria-label="$t('keyspace.refresh')"
                                                circle
                                                size="small"
                                                text
                                                @click.stop="refreshKeyspaceInfo(true)">
                                                <template #icon>
                                                    <n-icon :size="18"><refresh /></n-icon>
                                                </template>
                                            </n-button>
                                        </n-space>
                                        <n-data-table
                                            :columns="keyspaceColumns"
                                            :data="keyspaceDetailRows"
                                            :loading="keyspaceInfo.loading"
                                            :single-column="false"
                                            :single-line="false"
                                            max-height="50vh"
                                            size="small"
                                            striped>
                                            <template #empty>
                                                <n-empty :description="keyspaceInfo.error || $t('keyspace.empty')" size="small" />
                                            </template>
                                        </n-data-table>
                                        <n-text v-if="keyspaceInfo.loaded && keyspaceInfo.unavailable.length" type="warning">
                                            {{ $t('keyspace.unavailable', { n: keyspaceInfo.unavailable.length }) }}
                                        </n-text>
                                        <div
                                            v-if="keyspaceInfo.loaded && keyspaceInfo.unavailable.length"
                                            class="keyspace-unavailable">
                                            <div v-for="addr in keyspaceInfo.unavailable" :key="addr">{{ addr }}</div>
                                        </div>
                                        <n-text v-if="keyspaceInfo.error" depth="3">{{ keyspaceInfo.error }}</n-text>
                                    </n-space>
                                </n-tooltip>
                            </n-space>
                        </template>
                    </n-statistic>
                </n-gi>
                <n-gi :span="6">
                    <n-statistic :label="$t('status.memory_used')" :value="usedMemory[0]">
                        <template #suffix>{{ usedMemory[1] }}</template>
                    </n-statistic>
                </n-gi>
            </n-grid>
        </n-card>
        <n-card class="flex-item-expand" content-style="padding: 0; height: 100%;" embedded style="overflow: hidden">
            <n-tabs
                v-model:value="tabVal"
                :tabs-padding="20"
                pane-style="padding: 10px; box-sizing: border-box; display: flex; flex-direction: column; flex-grow: 1;"
                size="large"
                style="height: 100%; overflow: hidden"
                type="line">
                <template #suffix>
                    <div v-if="tabVal === 'info'" style="padding-right: 10px">
                        <n-input v-model:value="infoFilter.keyword" clearable placeholder="">
                            <template #prefix>
                                <icon-button :icon="Filter" size="18" />
                            </template>
                        </n-input>
                    </div>
                </template>

                <!-- activity tab pane -->
                <n-tab-pane
                    :tab="$t('status.activity_status')"
                    class="line-chart"
                    display-directive="show:lazy"
                    name="activity">
                    <div class="line-chart">
                        <div class="line-chart-item">
                            <Line :data="cmdRate" :options="chartOption" />
                        </div>
                        <div class="line-chart-item">
                            <Line :data="connectedClients" :options="chartOption" />
                        </div>
                        <div class="line-chart-item">
                            <Line :data="memoryUsage" :options="byteChartOption" />
                        </div>
                        <div class="line-chart-item">
                            <Line :data="networkRate" :options="byteChartOption" />
                        </div>
                    </div>
                </n-tab-pane>

                <!-- info tab pane -->
                <n-tab-pane :tab="$t('status.server_info')" name="info">
                    <n-space :wrap="false" :wrap-item="false" class="flex-item-expand">
                        <n-space align="end" item-style="padding: 0 5px;" vertical>
                            <n-button
                                v-for="(v, k) in serverInfo"
                                :key="k"
                                :disabled="isEmpty(v)"
                                :focusable="false"
                                :type="infoFilter.group === k ? 'primary' : 'default'"
                                secondary
                                size="small"
                                @click="onFilterGroup(k)">
                                <span style="min-width: 80px">{{ k }}</span>
                            </n-button>
                        </n-space>
                        <n-data-table
                            :columns="[
                                {
                                    title: $t('common.key'),
                                    key: 'key',
                                    defaultSortOrder: 'ascend',
                                    minWidth: 80,
                                    titleAlign: 'center',
                                    filterOptionValue: infoFilter.keyword,
                                    filter(value, row) {
                                        return !!~row.key.indexOf(value.toString())
                                    },
                                },
                                { title: $t('common.value'), titleAlign: 'center', key: 'value' },
                            ]"
                            :data="info"
                            :loading="pageState.loading"
                            :single-line="false"
                            class="flex-item-expand"
                            flex-height
                            striped />
                    </n-space>
                </n-tab-pane>

                <!-- deploy topology tab pane -->
                <n-tab-pane :tab="$t('status.deploy_topology')" display-directive="show:lazy" name="topology">
                    <content-deploy-topology
                        :pause="props.pause || tabVal !== 'topology'"
                        :server="props.server"
                        :refresh-token="topologyToken" />
                </n-tab-pane>
            </n-tabs>
        </n-card>
    </n-space>
</template>

<style lang="scss" scoped>
@use '@/styles/content';

.line-chart {
    display: flex;
    flex-wrap: wrap;
    width: 100%;
    height: 100%;

    &-item {
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;
        width: 50%;
        height: 50%;
        padding: 10px;
        box-sizing: border-box;
    }
}

.keyspace-unavailable {
    max-height: 120px;
    overflow: auto;
    font-size: 12px;
}

.key-count-actions {
    flex-wrap: nowrap;
    white-space: nowrap;
}

.key-count-details {
    flex: 0 0 auto;
}
</style>
