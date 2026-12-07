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
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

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

const confirmText = computed(() => ({
    trash: {
        title: t('Move menu to trash?'),
        confirm: t('Move to trash'),
        description: t('It disappears from the sidebar and its permissions stop working, along with its children’s.'),
    },
    restore: {
        title: t('Restore menu?'),
        confirm: t('Restore'),
        description: t('Its permissions start working again.'),
    },
    delete: {
        title: t('Delete menu permanently?'),
        confirm: t('Delete permanently'),
        description: t('Its permissions are removed from every role. This cannot be undone.'),
    },
}));

const options = {
    preserveScroll: true,
    onError: (errors: Record<string, string>) => push(Object.values(errors)[0] ?? t('Something went wrong.'), 'error'),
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
    return active ? 'border-accent font-medium text-ink' : 'border-transparent text-muted hover:text-ink';
}
</script>

<template>
    <AppLayout :title="t('Menus')">
        <template #actions>
            <Button v-if="can('menus.create')" :href="admin('/menus/create')">
                <Plus class="size-4" aria-hidden="true" />
                {{ t('New menu') }}
            </Button>
        </template>

        <div class="mb-6 flex gap-6 border-b border-rule text-sm">
            <Link
                :href="admin('/menus')"
                class="-mb-px rounded-t-chip border-b-2 pb-2.5 transition-colors duration-(--dur-micro) focus-visible:outline-2 focus-visible:outline-focus"
                :class="tabClass(!filters.trashed)"
                >{{ t('Menus') }}</Link
            >
            <Link
                v-if="can('menus.restore') || can('menus.delete')"
                :href="admin('/menus?trashed=1')"
                class="-mb-px rounded-t-chip border-b-2 pb-2.5 transition-colors duration-(--dur-micro) focus-visible:outline-2 focus-visible:outline-focus"
                :class="tabClass(filters.trashed)"
            >
                {{ t('Trash') }}
            </Link>
        </div>

        <div class="overflow-x-auto">
            <table class="w-full text-left text-sm">
                <thead class="border-b border-rule-2 text-sm text-muted">
                    <tr>
                        <th scope="col" class="px-3 py-3 font-medium">{{ t('Menu') }}</th>
                        <th scope="col" class="px-3 py-3 font-medium">{{ t('Path') }}</th>
                        <th scope="col" class="px-3 py-3 font-medium">{{ t('Permissions') }}</th>
                        <th scope="col" class="px-3 py-3 font-medium">{{ t('Status') }}</th>
                        <th scope="col" class="px-3 py-3" />
                    </tr>
                </thead>
                <tbody class="divide-y divide-rule">
                    <tr v-for="{ menu, depth, first, last } in rows" :key="menu.id">
                        <td class="px-3 py-3">
                            <div class="flex items-center gap-2" :style="{ paddingLeft: `${depth * 1.5}rem` }">
                                <span v-if="depth" class="text-rule-2" aria-hidden="true">└</span>
                                <NavIcon :name="menu.icon" class="size-4 text-muted" />
                                <div>
                                    <p class="font-medium">{{ menu.title }}</p>
                                    <p class="measured text-xs text-muted">{{ menu.key }}</p>
                                </div>
                            </div>
                        </td>
                        <td class="px-3 py-3">
                            <span v-if="menu.path" class="measured text-xs">{{ menu.path }}</span>
                            <span v-else class="text-muted">{{ t('Group') }}</span>
                        </td>
                        <td class="px-3 py-3">
                            <span v-if="!menu.path" class="text-xs text-muted">{{ t('Group') }}</span>
                            <div v-else class="flex flex-wrap items-center gap-1">
                                <Badge v-for="permission in menu.permissions" :key="permission.id">{{
                                    permission.action
                                }}</Badge>
                                <span v-if="!menu.permissions?.length" class="text-xs text-accent">{{
                                    t('No permissions')
                                }}</span>
                                <Link
                                    v-if="can('permissions.view') && !menu.deleted_at"
                                    :href="admin(`/permissions?menu=${menu.id}`)"
                                    class="ml-1 text-xs text-muted underline underline-offset-4 hover:text-ink"
                                >
                                    {{ t('Manage') }}
                                </Link>
                            </div>
                        </td>
                        <td class="px-3 py-3">
                            <Badge v-if="menu.deleted_at" tone="danger">{{ t('Trashed') }}</Badge>
                            <Badge v-else-if="menu.is_active" tone="success">{{ t('Active') }}</Badge>
                            <Badge v-else>{{ t('Inactive') }}</Badge>
                        </td>
                        <td class="px-3 py-3">
                            <div class="flex justify-end gap-1">
                                <template v-if="menu.deleted_at">
                                    <Button
                                        v-if="can('menus.restore')"
                                        variant="ghost"
                                        size="sm"
                                        @click="pending = { menu, action: 'restore' }"
                                    >
                                        <ArchiveRestore class="size-4" aria-hidden="true" />
                                        {{ t('Restore') }}
                                    </Button>
                                    <Button
                                        v-if="can('menus.delete')"
                                        variant="ghost"
                                        size="sm"
                                        class="text-bad"
                                        @click="pending = { menu, action: 'delete' }"
                                    >
                                        <Trash2 class="size-4" aria-hidden="true" />
                                        {{ t('Delete') }}
                                    </Button>
                                </template>
                                <template v-else>
                                    <template v-if="can('menus.update')">
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            :disabled="first"
                                            :aria-label="t('Move up')"
                                            @click="move(menu, 'up')"
                                        >
                                            <ArrowUp class="size-4" aria-hidden="true" />
                                        </Button>
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            :disabled="last"
                                            :aria-label="t('Move down')"
                                            @click="move(menu, 'down')"
                                        >
                                            <ArrowDown class="size-4" aria-hidden="true" />
                                        </Button>
                                        <Button variant="ghost" size="sm" :href="admin(`/menus/${menu.id}/edit`)">
                                            <Pencil class="size-4" aria-hidden="true" />
                                            {{ t('Edit') }}
                                        </Button>
                                    </template>
                                    <Button
                                        v-if="can('menus.soft-delete') && menu.key !== 'menus'"
                                        variant="ghost"
                                        size="sm"
                                        class="text-bad"
                                        @click="pending = { menu, action: 'trash' }"
                                    >
                                        <Trash2 class="size-4" aria-hidden="true" />
                                        {{ t('Trash') }}
                                    </Button>
                                </template>
                            </div>
                        </td>
                    </tr>
                    <tr v-if="rows.length === 0">
                        <td colspan="5" class="px-4 py-12 text-center text-muted">
                            {{ filters.trashed ? t('Trash is empty.') : t('No menus yet.') }}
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
