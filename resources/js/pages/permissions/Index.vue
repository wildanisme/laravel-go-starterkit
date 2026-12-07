<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { router } from '@inertiajs/vue3';
import { Pencil, Plus, Trash2 } from 'lucide-vue-next';
import { computed, reactive, ref, watch } from 'vue';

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
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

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

const columns = computed<Column[]>(() => [
    { key: 'name', label: t('Permission') },
    { key: 'menu', label: t('Menu') },
    { key: 'roles_count', label: t('Roles') },
    { key: 'actions', label: '', class: 'text-right' },
]);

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
        onError: (errors) => push(Object.values(errors)[0] ?? t('Something went wrong.'), 'error'),
    });
}

function deleteDescription(permission: Permission | null): string {
    if (!permission) return '';
    const roles = permission.roles_count ?? 0;
    const impact =
        roles === 0
            ? t('No role has it yet.')
            : roles === 1
              ? t('1 role will lose it.')
              : t(':count roles will lose it.', { count: roles });

    return [
        t(':name will be deleted permanently.', { name: permission.name }),
        impact,
        t('Routes that check it will deny everyone except super admins.'),
    ].join(' ');
}
</script>

<template>
    <AppLayout :title="t('Permissions')">
        <template #actions>
            <Button
                v-if="can('permissions.create')"
                :href="filters.menu ? admin(`/permissions/create?menu=${filters.menu}`) : admin('/permissions/create')"
            >
                <Plus class="size-4" aria-hidden="true" />
                {{ t('New permission') }}
            </Button>
        </template>

        <div class="mb-4 flex flex-wrap items-center gap-3">
            <SearchInput v-model="filters.search" :placeholder="t('Search name or label')" />
            <div class="w-64">
                <Select v-model="filters.menu" :aria-label="t('Filter by menu')">
                    <option value="">{{ t('All menus') }}</option>
                    <option v-for="menu in menus" :key="menu.id" :value="menu.id">{{ menuTitle(menu) }}</option>
                </Select>
            </div>
        </div>

        <DataTable :columns="columns" :rows="permissions.data" :empty="t('No permissions match these filters.')">
            <template #name="{ row }">
                <p class="measured text-xs font-medium text-cool">{{ row.name }}</p>
                <p class="text-xs text-muted">{{ row.label }}</p>
            </template>
            <template #menu="{ row }">
                <span>{{ menuTitle(row.menu) }}</span>
                <Badge v-if="row.menu?.deleted_at" tone="danger" class="ml-2">{{ t('Trashed') }}</Badge>
                <Badge v-else-if="row.menu && !row.menu.is_active" class="ml-2">{{ t('Inactive') }}</Badge>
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
                        {{ t('Edit') }}
                    </Button>
                    <Button
                        v-if="can('permissions.delete')"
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

        <Pagination
            class="mt-4"
            :links="permissions.links"
            :from="permissions.from"
            :to="permissions.to"
            :total="permissions.total"
        />

        <ConfirmDialog
            :open="deleting !== null"
            :title="t('Delete permission?')"
            :description="deleteDescription(deleting)"
            :confirm-label="t('Delete permission')"
            :processing="processing"
            @confirm="destroy"
            @cancel="deleting = null"
        />
    </AppLayout>
</template>
