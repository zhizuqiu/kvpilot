<script setup>
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import useDialogStore from 'stores/dialog.js'
import useConnectionStore from 'stores/connections.js'
import { ConnectionType } from '@/consts/connection_type.js'
import { getSelectedConnectionNames } from '@/utils/connection_export.js'

const dialogStore = useDialogStore()
const connectionStore = useConnectionStore()
const { t } = useI18n()
const checkedKeys = ref([])
const expandedKeys = ref([])
const exporting = ref(false)

const selectedNames = computed(() =>
    getSelectedConnectionNames(connectionStore.connections, checkedKeys.value),
)

watch(
    () => dialogStore.exportConnectionsDialogVisible,
    (visible) => {
        if (visible) {
            checkedKeys.value = []
            expandedKeys.value = connectionStore.connections
                .filter((item) => item.type === ConnectionType.Group)
                .map((item) => item.key)
        }
    },
)

const onConfirm = async () => {
    if (selectedNames.value.length === 0 || exporting.value) {
        return
    }

    exporting.value = true
    try {
        const success = await connectionStore.exportConnections(selectedNames.value)
        if (success) {
            dialogStore.closeExportConnectionsDialog()
        }
    } catch (error) {
        $message.error(error?.message || t('interface.export_conn_failed'))
    } finally {
        exporting.value = false
    }
}

const onClose = () => {
    if (!exporting.value) {
        dialogStore.closeExportConnectionsDialog()
    }
}
</script>

<template>
    <n-modal
        v-model:show="dialogStore.exportConnectionsDialogVisible"
        :closable="false"
        :mask-closable="false"
        :show-icon="false"
        :title="$t('interface.export_conn')"
        close-on-esc
        preset="dialog"
        transform-origin="center"
        @esc="onClose">
        <n-space vertical :size="12">
            <n-text depth="3">{{ $t('interface.export_conn_tip') }}</n-text>
            <n-tree
                v-if="connectionStore.connections.length > 0"
                v-model:checked-keys="checkedKeys"
                v-model:expanded-keys="expandedKeys"
                :checkable="true"
                check-strategy="child"
                :data="connectionStore.connections"
                :disabled="exporting"
                :selectable="false"
                block-line
                cascade
                class="export-connections-tree" />
            <n-empty v-else :description="$t('interface.empty_server_list')" />
            <n-text depth="3">{{ $t('interface.export_conn_selected', { count: selectedNames.length }) }}</n-text>
            <n-text depth="3" class="security-tip">{{ $t('interface.export_conn_sensitive_tip') }}</n-text>
        </n-space>

        <template #action>
            <div class="flex-item n-dialog__action">
                <n-button :disabled="exporting" :focusable="false" @click="onClose">
                    {{ $t('common.cancel') }}
                </n-button>
                <n-button
                    :disabled="selectedNames.length === 0"
                    :focusable="false"
                    :loading="exporting"
                    type="primary"
                    @click="onConfirm">
                    {{ $t('interface.export_conn_confirm') }}
                </n-button>
            </div>
        </template>
    </n-modal>
</template>

<style lang="scss" scoped>
.export-connections-tree {
    max-height: 360px;
    overflow: auto;
}

.security-tip {
    font-size: 12px;
}
</style>
