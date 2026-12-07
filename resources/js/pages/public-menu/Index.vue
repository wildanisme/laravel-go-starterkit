<script setup lang="ts">
import { router } from '@inertiajs/vue3';
import { CornerDownRight, ExternalLink, Pencil, Plus, Trash2 } from 'lucide-vue-next';
import { computed, ref } from 'vue';

import Badge from '@/components/ui/Badge.vue';
import Button from '@/components/ui/Button.vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import DataTable from '@/components/ui/DataTable.vue';
import { admin } from '@/composables/useAdmin';
import { useCan } from '@/composables/useCan';
import { useI18n } from '@/composables/useI18n';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Column, PublicMenuItem } from '@/types';

const props = defineProps<{ items: PublicMenuItem[] }>();

const { t } = useI18n();
const can = useCan();

// Top-level items, each followed by the items under it.
const rows = computed(() =>
    props.items
        .filter((item) => item.parent_id === null)
        .flatMap((parent) => [parent, ...props.items.filter((item) => item.parent_id === parent.id)]),
);

const columns = computed<Column[]>(() => [
    { key: 'label', label: t('Label') },
    { key: 'url', label: t('Link') },
    { key: 'status', label: t('Status') },
    { key: 'sort_order', label: t('Order') },
    { key: 'actions', label: '', class: 'text-right' },
]);

const deleting = ref<PublicMenuItem | null>(null);
const processing = ref(false);

function destroy() {
    if (!deleting.value) return;
    router.delete(admin(`/public-menu/${deleting.value.id}`), {
        preserveScroll: true,
        onStart: () => (processing.value = true),
        onFinish: () => {
            processing.value = false;
            deleting.value = null;
        },
    });
}
</script>

<template>
    <AppLayout :title="t('Public menu')">
        <template #actions>
            <Button v-if="can('public-menu.create')" :href="admin('/public-menu/create')">
                <Plus class="size-4" aria-hidden="true" />
                {{ t('New menu item') }}
            </Button>
        </template>

        <DataTable
            :columns="columns"
            :rows="rows"
            :empty="t('No menu items yet. The public site shows no navigation.')"
        >
            <template #label="{ row }">
                <span class="flex items-center gap-2 font-medium" :class="{ 'pl-6': row.parent_id }">
                    <CornerDownRight v-if="row.parent_id" class="size-4 text-muted" aria-hidden="true" />
                    {{ row.label }}
                </span>
            </template>
            <template #url="{ row }">
                <a
                    :href="row.url"
                    target="_blank"
                    rel="noopener"
                    class="measured inline-flex items-center gap-1 rounded-chip text-xs text-muted hover:text-ink focus-visible:outline-2 focus-visible:outline-focus"
                >
                    {{ row.url }}
                    <ExternalLink class="size-3" :aria-label="t('opens in a new tab')" />
                </a>
            </template>
            <template #status="{ row }">
                <Badge :tone="row.is_active ? 'success' : 'neutral'">
                    {{ row.is_active ? t('Active') : t('Inactive') }}
                </Badge>
            </template>
            <template #sort_order="{ row }">
                <span class="measured">{{ row.sort_order }}</span>
            </template>
            <template #actions="{ row }">
                <div class="flex justify-end gap-1">
                    <Button
                        v-if="can('public-menu.update')"
                        variant="ghost"
                        size="sm"
                        :href="admin(`/public-menu/${row.id}/edit`)"
                    >
                        <Pencil class="size-4" aria-hidden="true" />
                        {{ t('Edit') }}
                    </Button>
                    <Button
                        v-if="can('public-menu.delete')"
                        variant="ghost"
                        size="sm"
                        class="text-bad"
                        @click="deleting = row"
                    >
                        <Trash2 class="size-4" aria-hidden="true" />
                        {{ t('Delete') }}
                    </Button>
                </div>
            </template>
        </DataTable>

        <ConfirmDialog
            :open="deleting !== null"
            :title="t('Delete menu item?')"
            :description="
                deleting
                    ? t(':name and the items under it will be deleted. This cannot be undone.', {
                          name: deleting.label,
                      })
                    : ''
            "
            :confirm-label="t('Delete item')"
            :processing="processing"
            @confirm="destroy"
            @cancel="deleting = null"
        />
    </AppLayout>
</template>
