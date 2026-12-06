<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { Link, router } from '@inertiajs/vue3';
import { ArchiveRestore, ArrowDown, ArrowUp, Pencil, Plus, Trash2 } from 'lucide-vue-next';
import { computed, ref } from 'vue';

import NavIcon from '@/components/NavIcon.vue';
import Badge from '@/components/ui/Badge.vue';
import Button from '@/components/ui/Button.vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import { useCan } from '@/composables/useCan';
import { useToasts } from '@/composables/useToasts';
import AppLayout from '@/layouts/AppLayout.vue';
import type { Menu } from '@/types';

const props = defineProps<{ menus: Menu[]; filters: { trashed: boolean } }>();

const can = useCan();
const { push } = useToasts();

interface Row {
    menu: Menu;
    depth: number;
    first: boolean;
    last: boolean;
}

const rows = computed<Row[]>(() => {
    if (props.filters.trashed) return props.menus.map((menu) => ({ menu, depth: 0, first: true, last: true }));

    const ids = new Set(props.menus.map((menu) => menu.id));
    const walk = (parentId: number | null, depth: number): Row[] => {
        const siblings = props.menus.filter((menu) =>
            parentId === null ? menu.parent_id === null || !ids.has(menu.parent_id) : menu.parent_id === parentId,
        );
        return siblings.flatMap((menu, index) => [
            { menu, depth, first: index === 0, last: index === siblings.length - 1 },
            ...walk(menu.id, depth + 1),
        ]);
    };
    return walk(null, 0);
});

type Pending = { menu: Menu; action: 'trash' | 'restore' | 'delete' };
const pending = ref<Pending | null>(null);
const processing = ref(false);

const confirmText = {
    trash: {
        title: 'Move menu to trash?',
        confirm: 'Move to trash',
        description: 'It disappears from the sidebar and its permissions stop working, along with its children’s.',
    },
    restore: { title: 'Restore menu?', confirm: 'Restore', description: 'Its permissions start working again.' },
    delete: {
        title: 'Delete menu permanently?',
        confirm: 'Delete permanently',
        description: 'Its permissions are removed from every role. This cannot be undone.',
    },
};

const options = {
    preserveScroll: true,
    onError: (errors: Record<string, string>) => push(Object.values(errors)[0] ?? 'Something went wrong.', 'error'),
};

function confirm() {
    if (!pending.value) return;
    const { menu, action } = pending.value;
    const visit = {
        ...options,
        onStart: () => (processing.value = true),
        onFinish: () => {
            processing.value = false;
            pending.value = null;
        },
    };

    if (action === 'trash') router.delete(admin(`/menus/${menu.id}`), visit);
    if (action === 'restore') router.put(admin(`/trashed-menus/${menu.id}`), {}, visit);
    if (action === 'delete') router.delete(admin(`/trashed-menus/${menu.id}`), visit);
}

function move(menu: Menu, direction: 'up' | 'down') {
    router.put(admin(`/menus/${menu.id}/position`), { direction }, options);
}

function tabClass(active: boolean): string {
    return active
        ? 'border-zinc-900 text-zinc-900 dark:border-white dark:text-white'
        : 'border-transparent text-zinc-500 hover:text-zinc-900 dark:hover:text-white';
}
</script>

<template>
    <AppLayout title="Menus">
        <template #actions>
            <Button v-if="can('menus.create')" :href="admin('/menus/create')">
                <Plus class="size-4" aria-hidden="true" />
                New menu
            </Button>
        </template>

        <div class="mb-4 flex gap-6 border-b border-zinc-200 text-sm font-medium dark:border-zinc-800">
            <Link :href="admin('/menus')" class="-mb-px border-b-2 pb-2" :class="tabClass(!filters.trashed)"
                >Menus</Link
            >
            <Link
                v-if="can('menus.restore') || can('menus.delete')"
                :href="admin('/menus?trashed=1')"
                class="-mb-px border-b-2 pb-2"
                :class="tabClass(filters.trashed)"
            >
                Trash
            </Link>
        </div>

        <div class="overflow-x-auto rounded-xl border border-zinc-200 bg-white dark:border-zinc-800 dark:bg-zinc-900">
            <table class="w-full text-left text-sm">
                <thead
                    class="border-b border-zinc-200 text-xs text-zinc-500 uppercase dark:border-zinc-800 dark:text-zinc-400"
                >
                    <tr>
                        <th scope="col" class="px-4 py-3 font-medium">Menu</th>
                        <th scope="col" class="px-4 py-3 font-medium">Path</th>
                        <th scope="col" class="px-4 py-3 font-medium">Permissions</th>
                        <th scope="col" class="px-4 py-3 font-medium">Status</th>
                        <th scope="col" class="px-4 py-3" />
                    </tr>
                </thead>
                <tbody class="divide-y divide-zinc-100 dark:divide-zinc-800">
                    <tr v-for="{ menu, depth, first, last } in rows" :key="menu.id">
                        <td class="px-4 py-3">
                            <div class="flex items-center gap-2" :style="{ paddingLeft: `${depth * 1.5}rem` }">
                                <span v-if="depth" class="text-zinc-300 dark:text-zinc-600" aria-hidden="true">└</span>
                                <NavIcon :name="menu.icon" class="size-4 text-zinc-500" />
                                <div>
                                    <p class="font-medium">{{ menu.title }}</p>
                                    <p class="font-mono text-xs text-zinc-500 dark:text-zinc-400">{{ menu.key }}</p>
                                </div>
                            </div>
                        </td>
                        <td class="px-4 py-3 font-mono text-xs">{{ menu.path ?? '—' }}</td>
                        <td class="px-4 py-3">
                            <span v-if="!menu.path" class="text-xs text-zinc-400">Group</span>
                            <div v-else class="flex flex-wrap items-center gap-1">
                                <Badge v-for="permission in menu.permissions" :key="permission.id">{{
                                    permission.action
                                }}</Badge>
                                <span v-if="!menu.permissions?.length" class="text-xs text-amber-600"
                                    >No permissions</span
                                >
                                <Link
                                    v-if="can('permissions.view') && !menu.deleted_at"
                                    :href="admin(`/permissions?menu=${menu.id}`)"
                                    class="ml-1 text-xs text-zinc-500 underline underline-offset-4 hover:text-zinc-900 dark:hover:text-white"
                                >
                                    Manage
                                </Link>
                            </div>
                        </td>
                        <td class="px-4 py-3">
                            <Badge v-if="menu.deleted_at" tone="danger">Trashed</Badge>
                            <Badge v-else-if="menu.is_active" tone="success">Active</Badge>
                            <Badge v-else tone="warning">Inactive</Badge>
                        </td>
                        <td class="px-4 py-3">
                            <div class="flex justify-end gap-1">
                                <template v-if="menu.deleted_at">
                                    <Button
                                        v-if="can('menus.restore')"
                                        variant="ghost"
                                        size="sm"
                                        @click="pending = { menu, action: 'restore' }"
                                    >
                                        <ArchiveRestore class="size-4" aria-hidden="true" />
                                        Restore
                                    </Button>
                                    <Button
                                        v-if="can('menus.delete')"
                                        variant="ghost"
                                        size="sm"
                                        class="text-red-600"
                                        @click="pending = { menu, action: 'delete' }"
                                    >
                                        <Trash2 class="size-4" aria-hidden="true" />
                                        Delete
                                    </Button>
                                </template>
                                <template v-else>
                                    <template v-if="can('menus.update')">
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            :disabled="first"
                                            aria-label="Move up"
                                            @click="move(menu, 'up')"
                                        >
                                            <ArrowUp class="size-4" aria-hidden="true" />
                                        </Button>
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            :disabled="last"
                                            aria-label="Move down"
                                            @click="move(menu, 'down')"
                                        >
                                            <ArrowDown class="size-4" aria-hidden="true" />
                                        </Button>
                                        <Button variant="ghost" size="sm" :href="admin(`/menus/${menu.id}/edit`)">
                                            <Pencil class="size-4" aria-hidden="true" />
                                            Edit
                                        </Button>
                                    </template>
                                    <Button
                                        v-if="can('menus.soft-delete') && menu.key !== 'menus'"
                                        variant="ghost"
                                        size="sm"
                                        class="text-red-600"
                                        @click="pending = { menu, action: 'trash' }"
                                    >
                                        <Trash2 class="size-4" aria-hidden="true" />
                                        Trash
                                    </Button>
                                </template>
                            </div>
                        </td>
                    </tr>
                    <tr v-if="rows.length === 0">
                        <td colspan="5" class="px-4 py-12 text-center text-zinc-500 dark:text-zinc-400">
                            {{ filters.trashed ? 'Trash is empty.' : 'No menus yet.' }}
                        </td>
                    </tr>
                </tbody>
            </table>
        </div>

        <ConfirmDialog
            :open="pending !== null"
            :title="pending ? confirmText[pending.action].title : ''"
            :description="pending ? confirmText[pending.action].description : ''"
            :confirm-label="pending ? confirmText[pending.action].confirm : ''"
            :tone="pending?.action === 'restore' ? 'primary' : 'danger'"
            :processing="processing"
            @confirm="confirm"
            @cancel="pending = null"
        />
    </AppLayout>
</template>
