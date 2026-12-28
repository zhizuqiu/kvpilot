/**
 * Summarize per-node keyspace results for a Redis Cluster.
 * @param {{nodes?: string[], unavailable?: string[], databases?: Array<{keys?: number|string}>}} data
 * @returns {{totalKeys: number, availableNodes: number, totalNodes: number, unavailable: string[], status: 'complete'|'partial'|'unavailable'|'unknown'}}
 */
export function summarizeKeyspaceStats(data = {}) {
    const nodes = Array.isArray(data.nodes) ? data.nodes : []
    const unavailable = Array.isArray(data.unavailable) ? data.unavailable : []
    const databases = Array.isArray(data.databases) ? data.databases : []
    const totalKeys = databases.reduce((sum, row) => {
        const count = Number(row?.keys)
        return sum + (Number.isFinite(count) && count > 0 ? count : 0)
    }, 0)

    let status = 'unknown'
    if (nodes.length > 0 && unavailable.length === 0) {
        status = 'complete'
    } else if (nodes.length > 0) {
        status = 'partial'
    } else if (unavailable.length > 0) {
        status = 'unavailable'
    }

    return {
        totalKeys,
        availableNodes: nodes.length,
        totalNodes: nodes.length + unavailable.length,
        unavailable,
        status,
    }
}
