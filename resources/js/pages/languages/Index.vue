<script setup lang="ts">
import { router } from '@inertiajs/vue3';
import { Pencil, Plus, Trash2 } from 'lucide-vue-next';
import { computed, ref } from 'vue';

import Badge from '@/components/ui/Badge.vue';
import Button from '@/components/ui/Button.vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import DataTable from '@/components/ui/DataTable.vue';
import { admin } from '@/composables/useAdmin';
import { useCan } from '@/composables/useCan';
import { useI18n } from '@/composables/useI18n';
import { useToasts } from '@/composables/useToasts';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Column, Language } from '@/types';

const { t } = useI18n();

defineProps<{ languages: Language[] }>();

const can = useCan();
const { push } = useToasts();

const columns = computed<Column[]>(() => [
    { key: 'name', label: t('Language') },
    { key: 'status', label: t('Status') },
    { key: 'sort_order', label: t('Order') },
    { key: 'actions', label: '', class: 'text-right' },
]);

const deleting = ref<Language | null>(null);
const processing = ref(false);

function destroy() {
    if (!deleting.value) return;
    router.delete(admin(`/languages/${deleting.value.id}`), {
        preserveScroll: true,
        onStart: () => (processing.value = true),
        onFinish: () => {
            processing.value = false;
            deleting.value = null;
        },
        onError: (errors) => push(Object.values(errors)[0] ?? t('Something went wrong.'), 'error'),
    });
}
</script>

<template>
    <AppLayout :title="t('Languages')">
        <template #actions>
            <Button v-if="can('languages.create')" :href="admin('/languages/create')">
                <Plus class="size-4" aria-hidden="true" />
                {{ t('New language') }}
            </Button>
        </template>

        <DataTable :columns="columns" :rows="languages" :empty="t('No languages yet. The interface shows in English.')">
            <template #name="{ row }">
                <p class="font-medium" :lang="row.code">{{ row.name }}</p>
                <p class="measured text-xs text-muted">{{ row.code }}</p>
            </template>
            <template #status="{ row }">
                <div class="flex flex-wrap gap-1">
                    <Badge v-if="row.is_default" tone="info">{{ t('Default') }}</Badge>
                    <Badge :tone="row.is_active ? 'success' : 'neutral'">
                        {{ row.is_active ? t('Active') : t('Inactive') }}
                    </Badge>
                </div>
            </template>
            <template #sort_order="{ row }">
                <span class="measured">{{ row.sort_order }}</span>
            </template>
            <template #actions="{ row }">
                <div class="flex justify-end gap-1">
                    <Button
                        v-if="can('languages.update')"
                        variant="ghost"
                        size="sm"
                        :href="admin(`/languages/${row.id}/edit`)"
                    >
                        <Pencil class="size-4" aria-hidden="true" />
                        {{ t('Edit') }}
                    </Button>
                    <Button
                        v-if="can('languages.delete') && !row.is_default"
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
            :title="t('Delete language?')"
            :description="
                deleting
                    ? t(
                          ':name and every translation written for it will be deleted. People who chose it see their next choice. This cannot be undone.',
                          { name: deleting.name },
                      )
                    : ''
            "
            :confirm-label="t('Delete language')"
            :processing="processing"
            @confirm="destroy"
            @cancel="deleting = null"
        />
    </AppLayout>
</template>
