<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { router } from '@inertiajs/vue3';
import { Pencil, Plus, Trash2 } from 'lucide-vue-next';
import { reactive, ref, watch } from 'vue';

import Badge from '@/components/ui/Badge.vue';
import Button from '@/components/ui/Button.vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import DataTable from '@/components/ui/DataTable.vue';
import Pagination from '@/components/ui/Pagination.vue';
import SearchInput from '@/components/ui/SearchInput.vue';
import Select from '@/components/ui/Select.vue';
import { useCan } from '@/composables/useCan';
import { menuTitle } from '@/composables/useMenuTitle';
import { useToasts } from '@/composables/useToasts';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Column, Menu, Paginated, Permission } from '@/types';

const props = defineProps<{
    permissions: Paginated<Permission>;
    menus: Menu[];
    filters: { search: string; menu: number };
}>();

const can = useCan();
const { push } = useToasts();

const filters = reactive({ search: props.filters.search, menu: props.filters.menu || '' });

watch(filters, () => {
    const query = Object.fromEntries(Object.entries(filters).filter(([, value]) => value !== ''));
    router.get(admin('/permissions'), query, { preserveState: true, preserveScroll: true, replace: true });
});

const columns: Column[] = [
    { key: 'name', label: 'Permission' },
    { key: 'menu', label: 'Menu' },
    { key: 'roles_count', label: 'Roles' },
    { key: 'actions', label: '', class: 'text-right' },
];

const deleting = ref<Permission | null>(null);
const processing = ref(false);

function destroy() {
    if (!deleting.value) return;
    router.delete(admin(`/permissions/${deleting.value.id}`), {
        preserveScroll: true,
        onStart: () => (processing.value = true),
        onFinish: () => {
            processing.value = false;
            deleting.value = null;
        },
        onError: (errors) => push(Object.values(errors)[0] ?? 'Something went wrong.', 'error'),
    });
}

function deleteDescription(permission: Permission | null): string {
    if (!permission) return '';
    const roles = permission.roles_count ?? 0;
    const impact = roles ? `${roles} role${roles === 1 ? '' : 's'} will lose it.` : 'No role has it yet.';

    return `${permission.name} will be deleted permanently. ${impact} Routes that check it will deny everyone except super admins.`;
}
</script>

<template>
    <AppLayout title="Permissions">
        <template #actions>
            <Button
                v-if="can('permissions.create')"
                :href="filters.menu ? admin(`/permissions/create?menu=${filters.menu}`) : admin('/permissions/create')"
            >
                <Plus class="size-4" aria-hidden="true" />
                New permission
            </Button>
        </template>

        <div class="mb-4 flex flex-wrap items-center gap-3">
            <SearchInput v-model="filters.search" placeholder="Search name or label" />
            <div class="w-64">
                <Select v-model="filters.menu" aria-label="Filter by menu">
                    <option value="">All menus</option>
                    <option v-for="menu in menus" :key="menu.id" :value="menu.id">{{ menuTitle(menu) }}</option>
                </Select>
            </div>
        </div>

        <DataTable :columns="columns" :rows="permissions.data" empty="No permissions match these filters.">
            <template #name="{ row }">
                <p class="font-mono text-xs font-medium">{{ row.name }}</p>
                <p class="text-xs text-zinc-500 dark:text-zinc-400">{{ row.label }}</p>
            </template>
            <template #menu="{ row }">
                <span>{{ menuTitle(row.menu) }}</span>
                <Badge v-if="row.menu?.deleted_at" tone="danger" class="ml-2">Trashed</Badge>
                <Badge v-else-if="row.menu && !row.menu.is_active" tone="warning" class="ml-2">Inactive</Badge>
            </template>
            <template #actions="{ row }">
                <div class="flex justify-end gap-1">
                    <Button
                        v-if="can('permissions.update')"
                        variant="ghost"
                        size="sm"
                        :href="admin(`/permissions/${row.id}/edit`)"
                    >
                        <Pencil class="size-4" aria-hidden="true" />
                        Edit
                    </Button>
                    <Button
                        v-if="can('permissions.delete')"
                        variant="ghost"
                        size="sm"
                        class="text-red-600"
                        @click="deleting = row"
                    >
                        <Trash2 class="size-4" aria-hidden="true" />
                        Delete
                    </Button>
                </div>
            </template>
        </DataTable>

        <Pagination
            class="mt-4"
            :links="permissions.links"
            :from="permissions.from"
            :to="permissions.to"
            :total="permissions.total"
        />

        <ConfirmDialog
            :open="deleting !== null"
            title="Delete permission?"
            :description="deleteDescription(deleting)"
            confirm-label="Delete permission"
            :processing="processing"
            @confirm="destroy"
            @cancel="deleting = null"
        />
    </AppLayout>
</template>
