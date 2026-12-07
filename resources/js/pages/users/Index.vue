<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { Link, router, usePage } from '@inertiajs/vue3';
import { ArchiveRestore, Pencil, Plus, Trash2, UserRoundSearch } from 'lucide-vue-next';
import { computed, reactive, ref, watch } from 'vue';

import Badge from '@/components/ui/Badge.vue';
import Button from '@/components/ui/Button.vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import DataTable from '@/components/ui/DataTable.vue';
import Pagination from '@/components/ui/Pagination.vue';
import SearchInput from '@/components/ui/SearchInput.vue';
import Select from '@/components/ui/Select.vue';
import { useCan } from '@/composables/useCan';
import { useToasts } from '@/composables/useToasts';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Column, Paginated, Role, SharedProps, UserWithRoles } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

const props = defineProps<{
    users: Paginated<UserWithRoles>;
    roles: Role[];
    filters: { search: string; role: number; status: string; trashed: boolean };
    manageable: number[];
}>();

const can = useCan();
const { push } = useToasts();

const filters = reactive({
    search: props.filters.search,
    role: props.filters.role || '',
    status: props.filters.status,
});

watch(filters, () => {
    router.get(
        admin('/users'),
        { ...filters, trashed: props.filters.trashed || undefined },
        { preserveState: true, preserveScroll: true, replace: true },
    );
});

const columns = computed<Column[]>(() => [
    { key: 'name', label: t('User') },
    { key: 'roles', label: t('Roles') },
    { key: 'status', label: t('Status') },
    { key: 'actions', label: '', class: 'text-right' },
]);

type Pending = { user: UserWithRoles; action: 'trash' | 'restore' | 'delete' | 'impersonate' };
const pending = ref<Pending | null>(null);
const processing = ref(false);

const auth = computed(() => usePage<SharedProps>().props.auth);

function canImpersonate(user: UserWithRoles): boolean {
    return (
        auth.value.isSuperAdmin &&
        !auth.value.impersonator &&
        user.id !== auth.value.user?.id &&
        user.is_active &&
        !user.roles?.some((role) => role.name === 'super-admin')
    );
}

const confirmText = computed(() => ({
    trash: {
        title: t('Move user to trash?'),
        confirm: t('Move to trash'),
        description: t('They will no longer be able to log in. You can restore them later.'),
    },
    restore: {
        title: t('Restore user?'),
        confirm: t('Restore'),
        description: t('They will be able to log in again if their account is active.'),
    },
    delete: {
        title: t('Delete user permanently?'),
        confirm: t('Delete permanently'),
        description: t('This cannot be undone.'),
    },
    impersonate: {
        title: t('Sign in as :name?', { name: pending.value?.user.name ?? '' }),
        confirm: t('Impersonate'),
        description: t(
            'You’ll see the panel exactly as they do. Anything you change is recorded under their name and yours. Stop from the bar at the top of every page.',
        ),
    },
}));

function confirm() {
    if (!pending.value) return;
    const { user, action } = pending.value;
    const options = {
        preserveScroll: true,
        onStart: () => (processing.value = true),
        onFinish: () => {
            processing.value = false;
            pending.value = null;
        },
        onError: (errors: Record<string, string>) =>
            push(Object.values(errors)[0] ?? t('Something went wrong.'), 'error'),
    };

    if (action === 'trash') router.delete(admin(`/users/${user.id}`), options);
    if (action === 'restore') router.put(admin(`/trashed-users/${user.id}`), {}, options);
    if (action === 'delete') router.delete(admin(`/trashed-users/${user.id}`), options);
    if (action === 'impersonate') router.post(admin(`/users/${user.id}/impersonation`), {}, options);
}

function tabClass(active: boolean): string {
    return active ? 'border-accent font-medium text-ink' : 'border-transparent text-muted hover:text-ink';
}
</script>

<template>
    <AppLayout :title="t('Users')">
        <template #actions>
            <Button v-if="can('users.create')" :href="admin('/users/create')">
                <Plus class="size-4" aria-hidden="true" />
                {{ t('New user') }}
            </Button>
        </template>

        <div class="mb-6 flex gap-6 border-b border-rule text-sm">
            <Link
                :href="admin('/users')"
                class="-mb-px rounded-t-chip border-b-2 pb-2.5 transition-colors duration-(--dur-micro) focus-visible:outline-2 focus-visible:outline-focus"
                :class="tabClass(!props.filters.trashed)"
            >
                {{ t('Users') }}
            </Link>
            <Link
                v-if="can('users.restore') || can('users.delete')"
                :href="admin('/users?trashed=1')"
                class="-mb-px rounded-t-chip border-b-2 pb-2.5 transition-colors duration-(--dur-micro) focus-visible:outline-2 focus-visible:outline-focus"
                :class="tabClass(props.filters.trashed)"
            >
                {{ t('Trash') }}
            </Link>
        </div>

        <div class="mb-4 flex flex-wrap items-center gap-3">
            <SearchInput v-model="filters.search" :placeholder="t('Search name or email')" />
            <div class="w-40">
                <Select v-model="filters.role" :aria-label="t('Filter by role')">
                    <option value="">{{ t('All roles') }}</option>
                    <option v-for="role in roles" :key="role.id" :value="role.id">{{ role.label }}</option>
                </Select>
            </div>
            <div class="w-36">
                <Select v-model="filters.status" :aria-label="t('Filter by status')">
                    <option value="">{{ t('Any status') }}</option>
                    <option value="active">{{ t('Active') }}</option>
                    <option value="inactive">{{ t('Inactive') }}</option>
                </Select>
            </div>
        </div>

        <DataTable :columns="columns" :rows="users.data" :empty="t('No users match these filters.')">
            <template #name="{ row }">
                <p class="font-medium">{{ row.name }}</p>
                <p class="text-xs text-muted">{{ row.email }}</p>
            </template>
            <template #roles="{ row }">
                <div class="flex flex-wrap gap-1">
                    <Badge v-for="role in row.roles" :key="role.id">{{ role.label }}</Badge>
                    <span v-if="!row.roles?.length" class="text-muted">{{ t('None') }}</span>
                </div>
            </template>
            <template #status="{ row }">
                <Badge v-if="row.deleted_at" tone="danger">{{ t('Trashed') }}</Badge>
                <Badge v-else-if="row.is_active" tone="success">{{ t('Active') }}</Badge>
                <Badge v-else>{{ t('Inactive') }}</Badge>
            </template>
            <template #actions="{ row }">
                <div class="flex justify-end gap-1">
                    <template v-if="row.deleted_at">
                        <Button
                            v-if="can('users.restore') && props.manageable.includes(row.id)"
                            variant="ghost"
                            size="sm"
                            @click="pending = { user: row, action: 'restore' }"
                        >
                            <ArchiveRestore class="size-4" aria-hidden="true" />
                            {{ t('Restore') }}
                        </Button>
                        <Button
                            v-if="can('users.delete') && props.manageable.includes(row.id)"
                            variant="ghost"
                            size="sm"
                            class="text-bad"
                            @click="pending = { user: row, action: 'delete' }"
                        >
                            <Trash2 class="size-4" aria-hidden="true" />
                            {{ t('Delete') }}
                        </Button>
                    </template>
                    <template v-else>
                        <Button
                            v-if="canImpersonate(row)"
                            variant="ghost"
                            size="sm"
                            @click="pending = { user: row, action: 'impersonate' }"
                        >
                            <UserRoundSearch class="size-4" aria-hidden="true" />
                            {{ t('Impersonate') }}
                        </Button>
                        <Button
                            v-if="can('users.update') && props.manageable.includes(row.id)"
                            variant="ghost"
                            size="sm"
                            :href="admin(`/users/${row.id}/edit`)"
                        >
                            <Pencil class="size-4" aria-hidden="true" />
                            {{ t('Edit') }}
                        </Button>
                        <Button
                            v-if="can('users.soft-delete') && props.manageable.includes(row.id)"
                            variant="ghost"
                            size="sm"
                            class="text-bad"
                            @click="pending = { user: row, action: 'trash' }"
                        >
                            <Trash2 class="size-4" aria-hidden="true" />
                            {{ t('Trash') }}
                        </Button>
                    </template>
                </div>
            </template>
        </DataTable>

        <Pagination class="mt-4" :links="users.links" :from="users.from" :to="users.to" :total="users.total" />

        <ConfirmDialog
            :open="pending !== null"
            :title="pending ? confirmText[pending.action].title : ''"
            :description="pending ? confirmText[pending.action].description : ''"
            :confirm-label="pending ? confirmText[pending.action].confirm : ''"
            :tone="pending?.action === 'restore' || pending?.action === 'impersonate' ? 'primary' : 'danger'"
            :processing="processing"
            @confirm="confirm"
            @cancel="pending = null"
        />
    </AppLayout>
</template>
