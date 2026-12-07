<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { router } from '@inertiajs/vue3';
import { Lock, Pencil, Plus, Trash2 } from 'lucide-vue-next';
import { computed, ref, watch } from 'vue';

import Badge from '@/components/ui/Badge.vue';
import Button from '@/components/ui/Button.vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import DataTable from '@/components/ui/DataTable.vue';
import Pagination from '@/components/ui/Pagination.vue';
import SearchInput from '@/components/ui/SearchInput.vue';
import { useCan } from '@/composables/useCan';
import { useToasts } from '@/composables/useToasts';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Column, Paginated, Role } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

const props = defineProps<{ roles: Paginated<Role>; filters: { search: string }; locked: string[] }>();

const can = useCan();
const { push } = useToasts();
const search = ref(props.filters.search);

watch(search, (value) => {
    router.get(
        admin('/roles'),
        { search: value || undefined },
        { preserveState: true, preserveScroll: true, replace: true },
    );
});

const columns = computed<Column[]>(() => [
    { key: 'label', label: t('Role') },
    { key: 'users_count', label: t('Users') },
    { key: 'permissions_count', label: t('Permissions') },
    { key: 'actions', label: '', class: 'text-right' },
]);

const deleting = ref<Role | null>(null);
const processing = ref(false);

function destroy() {
    if (!deleting.value) return;
    router.delete(admin(`/roles/${deleting.value.id}`), {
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
    <AppLayout :title="t('Roles')">
        <template #actions>
            <Button v-if="can('roles.create')" :href="admin('/roles/create')">
                <Plus class="size-4" aria-hidden="true" />
                {{ t('New role') }}
            </Button>
        </template>

        <div class="mb-4">
            <SearchInput v-model="search" :placeholder="t('Search roles')" />
        </div>

        <DataTable :columns="columns" :rows="roles.data" :empty="t('No roles found.')">
            <template #label="{ row }">
                <p class="font-medium">{{ row.label }}</p>
                <p class="measured text-xs text-muted">{{ row.name }}</p>
            </template>
            <template #permissions_count="{ row }">
                <Badge v-if="row.name === 'super-admin'" tone="success">{{ t('All') }}</Badge>
                <template v-else>{{ row.permissions_count }}</template>
            </template>
            <template #actions="{ row }">
                <div class="flex justify-end gap-1">
                    <span
                        v-if="row.name === 'super-admin'"
                        class="inline-flex items-center gap-1 px-2 text-xs text-muted"
                        :title="t('The super admin role always has every permission.')"
                    >
                        <Lock class="size-3.5" aria-hidden="true" />
                        {{ t('Locked') }}
                    </span>
                    <template v-else>
                        <Button
                            v-if="can('roles.update')"
                            variant="ghost"
                            size="sm"
                            :href="admin(`/roles/${row.id}/edit`)"
                        >
                            <Pencil class="size-4" aria-hidden="true" />
                            {{ t('Edit') }}
                        </Button>
                        <Button
                            v-if="can('roles.delete') && !locked.includes(row.name)"
                            variant="ghost"
                            size="sm"
                            class="text-bad"
                            @click="deleting = row"
                        >
                            <Trash2 class="size-4" aria-hidden="true" />
                            {{ t('Delete') }}
                        </Button>
                    </template>
                </div>
            </template>
        </DataTable>

        <Pagination class="mt-4" :links="roles.links" :from="roles.from" :to="roles.to" :total="roles.total" />

        <ConfirmDialog
            :open="deleting !== null"
            :title="t('Delete role?')"
            :description="
                deleting ? t(':name will be deleted permanently. This cannot be undone.', { name: deleting.label }) : ''
            "
            :confirm-label="t('Delete role')"
            :processing="processing"
            @confirm="destroy"
            @cancel="deleting = null"
        />
    </AppLayout>
</template>
