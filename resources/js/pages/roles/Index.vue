<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { router } from '@inertiajs/vue3';
import { Lock, Pencil, Plus, Trash2 } from 'lucide-vue-next';
import { ref, watch } from 'vue';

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

const columns: Column[] = [
    { key: 'label', label: 'Role' },
    { key: 'users_count', label: 'Users' },
    { key: 'permissions_count', label: 'Permissions' },
    { key: 'actions', label: '', class: 'text-right' },
];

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
        onError: (errors) => push(Object.values(errors)[0] ?? 'Something went wrong.', 'error'),
    });
}
</script>

<template>
    <AppLayout title="Roles">
        <template #actions>
            <Button v-if="can('roles.create')" :href="admin('/roles/create')">
                <Plus class="size-4" aria-hidden="true" />
                New role
            </Button>
        </template>

        <div class="mb-4">
            <SearchInput v-model="search" placeholder="Search roles" />
        </div>

        <DataTable :columns="columns" :rows="roles.data" empty="No roles found.">
            <template #label="{ row }">
                <p class="font-medium">{{ row.label }}</p>
                <p class="font-mono text-xs text-zinc-500 dark:text-zinc-400">{{ row.name }}</p>
            </template>
            <template #permissions_count="{ row }">
                <Badge v-if="row.name === 'super-admin'" tone="success">All</Badge>
                <template v-else>{{ row.permissions_count }}</template>
            </template>
            <template #actions="{ row }">
                <div class="flex justify-end gap-1">
                    <span
                        v-if="row.name === 'super-admin'"
                        class="inline-flex items-center gap-1 px-2 text-xs text-zinc-500"
                        title="The super admin role always has every permission."
                    >
                        <Lock class="size-3.5" aria-hidden="true" />
                        Locked
                    </span>
                    <template v-else>
                        <Button
                            v-if="can('roles.update')"
                            variant="ghost"
                            size="sm"
                            :href="admin(`/roles/${row.id}/edit`)"
                        >
                            <Pencil class="size-4" aria-hidden="true" />
                            Edit
                        </Button>
                        <Button
                            v-if="can('roles.delete') && !locked.includes(row.name)"
                            variant="ghost"
                            size="sm"
                            class="text-red-600"
                            @click="deleting = row"
                        >
                            <Trash2 class="size-4" aria-hidden="true" />
                            Delete
                        </Button>
                    </template>
                </div>
            </template>
        </DataTable>

        <Pagination class="mt-4" :links="roles.links" :from="roles.from" :to="roles.to" :total="roles.total" />

        <ConfirmDialog
            :open="deleting !== null"
            title="Delete role?"
            :description="deleting ? `${deleting.label} will be deleted permanently. This cannot be undone.` : ''"
            confirm-label="Delete role"
            :processing="processing"
            @confirm="destroy"
            @cancel="deleting = null"
        />
    </AppLayout>
</template>
