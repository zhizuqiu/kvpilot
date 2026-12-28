/**
 * Return selected leaf connection names in the same order as the connection tree.
 * A checked group includes every connection below it.
 * @param {Array} tree
 * @param {string[]} checkedKeys
 * @returns {string[]}
 */
export function getSelectedConnectionNames(tree, checkedKeys) {
    const checked = new Set(checkedKeys)
    const names = []
    const seen = new Set()

    const visit = (node, selectedByParent = false) => {
        const selected = selectedByParent || checked.has(node.key)
        if (Array.isArray(node.children)) {
            node.children.forEach((child) => visit(child, selected))
            return
        }
        if (selected && typeof node.name === 'string' && !seen.has(node.name)) {
            seen.add(node.name)
            names.push(node.name)
        }
    }

    tree.forEach((node) => visit(node))
    return names
}
