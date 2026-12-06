<script setup lang="ts">
import type { InertiaForm } from '@inertiajs/vue3';
import { computed } from 'vue';

import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import InputError from '@/components/ui/InputError.vue';
import type { Menu } from '@/types';

export interface RoleFormData {
    name: string;
    label: string;
    permission_ids: number[];
}

const props = defineProps<{ form: InertiaForm<RoleFormData>; menus: Menu[]; nameLocked?: boolean }>();

const actions = computed(() => {
    const seen = new Set<string>();
    for (const menu of props.menus) for (const permission of menu.permissions ?? []) seen.add(permission.action);

    const order = ['view', 'create', 'update', 'soft-delete', 'restore', 'delete'];
    return [...seen].sort((a, b) => (order.indexOf(a) + 1 || 99) - (order.indexOf(b) + 1 || 99) || a.localeCompare(b));
});

function permissionFor(menu: Menu, action: string) {
    return menu.permissions?.find((permission) => permission.action === action);
}

function rowIds(menu: Menu): number[] {
    return (menu.permissions ?? []).map((permission) => permission.id);
}

function rowChecked(menu: Menu): boolean {
    const ids = rowIds(menu);
    return ids.length > 0 && ids.every((id) => props.form.permission_ids.includes(id));
}

function toggleRow(menu: Menu) {
    const ids = rowIds(menu);
    const checked = rowChecked(menu);
    const rest = props.form.permission_ids.filter((id) => !ids.includes(id));
    // eslint-disable-next-line vue/no-mutating-props
    props.form.permission_ids = checked ? rest : [...rest, ...ids];
}

function title(menu: Menu): string {
    return menu.parent ? `${menu.parent.title} › ${menu.title}` : menu.title;
}
</script>

<template>
    <div class="grid gap-6">
        <div
            class="grid gap-4 rounded-xl border border-zinc-200 bg-white p-6 sm:grid-cols-2 dark:border-zinc-800 dark:bg-zinc-900"
        >
            <Field label="Label" for="label" :error="form.errors.label">
                <Input id="label" v-model="form.label" required :invalid="!!form.errors.label" />
            </Field>
            <Field label="Name" for="name" :error="form.errors.name">
                <Input
                    id="name"
                    v-model="form.name"
                    required
                    :disabled="nameLocked"
                    placeholder="e.g. editor"
                    :invalid="!!form.errors.name"
                />
                <template #hint><span class="text-xs text-zinc-500">Lowercase, numbers, dashes</span></template>
            </Field>
        </div>

        <div class="overflow-x-auto rounded-xl border border-zinc-200 bg-white dark:border-zinc-800 dark:bg-zinc-900">
            <table class="w-full text-sm">
                <thead
                    class="border-b border-zinc-200 text-xs text-zinc-500 uppercase dark:border-zinc-800 dark:text-zinc-400"
                >
                    <tr>
                        <th scope="col" class="px-4 py-3 text-left font-medium">Menu</th>
                        <th
                            v-for="action in actions"
                            :key="action"
                            scope="col"
                            class="px-3 py-3 text-center font-medium"
                        >
                            {{ action.replace('-', ' ') }}
                        </th>
                        <th scope="col" class="px-3 py-3 text-center font-medium">All</th>
                    </tr>
                </thead>
                <tbody class="divide-y divide-zinc-100 dark:divide-zinc-800">
                    <tr v-for="menu in menus" :key="menu.id">
                        <th scope="row" class="px-4 py-3 text-left font-medium">
                            {{ title(menu) }}
                            <span v-if="!menu.is_active" class="ml-1 text-xs font-normal text-zinc-400"
                                >(inactive)</span
                            >
                        </th>
                        <td v-for="action in actions" :key="action" class="px-3 py-3 text-center">
                            <input
                                v-if="permissionFor(menu, action)"
                                v-model="form.permission_ids"
                                type="checkbox"
                                :value="permissionFor(menu, action)!.id"
                                :aria-label="permissionFor(menu, action)!.name"
                                class="size-4 accent-zinc-900 dark:accent-white"
                            />
                        </td>
                        <td class="px-3 py-3 text-center">
                            <input
                                type="checkbox"
                                :checked="rowChecked(menu)"
                                :aria-label="`All ${menu.title} permissions`"
                                class="size-4 accent-zinc-900 dark:accent-white"
                                @change="toggleRow(menu)"
                            />
                        </td>
                    </tr>
                </tbody>
            </table>
        </div>
        <InputError :message="form.errors.permission_ids" />
    </div>
</template>
