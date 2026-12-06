<script setup lang="ts">
import type { InertiaForm } from '@inertiajs/vue3';
import { computed, type Directive } from 'vue';

import NavIcon from '@/components/NavIcon.vue';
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

const vIndeterminate: Directive<HTMLInputElement, boolean> = {
    mounted: (el, binding) => (el.indeterminate = binding.value),
    updated: (el, binding) => (el.indeterminate = binding.value),
};

interface Section {
    group: Menu | null;
    pages: Menu[];
}

/**
 * Groups own no permissions, so each group row is derived from its pages:
 * checked when every page permission is, half-checked when some are.
 */
const sections = computed<Section[]>(() => {
    const sections = new Map<string, Section & { order: [number, number] }>();
    for (const menu of props.menus) {
        const group = menu.parent ?? null;
        const key = group ? `group-${group.id}` : `page-${menu.id}`;
        const owner = group ?? menu;
        if (!sections.has(key)) sections.set(key, { group, pages: [], order: [owner.sort_order, owner.id] });
        sections.get(key)!.pages.push(menu);
    }

    return [...sections.values()].sort((a, b) => a.order[0] - b.order[0] || a.order[1] - b.order[1]);
});

const actions = computed(() => {
    const seen = new Set<string>();
    for (const menu of props.menus) for (const permission of menu.permissions ?? []) seen.add(permission.action);

    const order = ['view', 'create', 'update', 'soft-delete', 'restore', 'delete'];
    return [...seen].sort((a, b) => (order.indexOf(a) + 1 || 99) - (order.indexOf(b) + 1 || 99) || a.localeCompare(b));
});

function permissionFor(menu: Menu, action: string) {
    return menu.permissions?.find((permission) => permission.action === action);
}

function idsOf(menus: Menu[]): number[] {
    return menus.flatMap((menu) => (menu.permissions ?? []).map((permission) => permission.id));
}

function state(ids: number[]): 'all' | 'some' | 'none' {
    const selected = ids.filter((id) => props.form.permission_ids.includes(id)).length;
    if (selected === 0) return 'none';

    return selected === ids.length ? 'all' : 'some';
}

function toggle(ids: number[]) {
    const rest = props.form.permission_ids.filter((id) => !ids.includes(id));
    // eslint-disable-next-line vue/no-mutating-props
    props.form.permission_ids = state(ids) === 'all' ? rest : [...rest, ...ids];
}

function inactive(menu: Menu | null): boolean {
    return menu !== null && !menu.is_active;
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
                        <th scope="col" class="w-10 px-4 py-3"><span class="sr-only">All</span></th>
                        <th scope="col" class="px-2 py-3 text-left font-medium">Menu</th>
                        <th
                            v-for="action in actions"
                            :key="action"
                            scope="col"
                            class="px-3 py-3 text-center font-medium"
                        >
                            {{ action.replace('-', ' ') }}
                        </th>
                    </tr>
                </thead>
                <tbody>
                    <template
                        v-for="section in sections"
                        :key="section.group ? `g${section.group.id}` : `p${section.pages[0].id}`"
                    >
                        <tr
                            v-if="section.group"
                            class="border-t border-zinc-200 bg-zinc-50/70 dark:border-zinc-800 dark:bg-zinc-800/40"
                        >
                            <td class="px-4 py-2.5">
                                <input
                                    type="checkbox"
                                    :checked="state(idsOf(section.pages)) === 'all'"
                                    v-indeterminate="state(idsOf(section.pages)) === 'some'"
                                    :aria-label="`All ${section.group.title} permissions`"
                                    class="size-4 accent-zinc-900 dark:accent-zinc-400"
                                    @change="toggle(idsOf(section.pages))"
                                />
                            </td>
                            <th
                                scope="rowgroup"
                                :colspan="actions.length + 1"
                                class="px-2 py-2.5 text-left font-semibold"
                            >
                                <span class="inline-flex items-center gap-2">
                                    <NavIcon :name="section.group.icon" class="size-4 text-zinc-500" />
                                    {{ section.group.title }}
                                    <span class="text-xs font-normal text-zinc-400">group</span>
                                    <span v-if="inactive(section.group)" class="text-xs font-normal text-amber-600"
                                        >inactive</span
                                    >
                                </span>
                            </th>
                        </tr>
                        <tr
                            v-for="menu in section.pages"
                            :key="menu.id"
                            class="border-t border-zinc-100 dark:border-zinc-800"
                        >
                            <td class="px-4 py-2.5" :class="section.group ? 'pl-8' : ''">
                                <input
                                    type="checkbox"
                                    :checked="state(idsOf([menu])) === 'all'"
                                    v-indeterminate="state(idsOf([menu])) === 'some'"
                                    :aria-label="`All ${menu.title} permissions`"
                                    class="size-4 accent-zinc-900 dark:accent-zinc-400"
                                    @change="toggle(idsOf([menu]))"
                                />
                            </td>
                            <th
                                scope="row"
                                class="px-2 py-2.5 text-left font-medium"
                                :class="section.group ? 'pl-6' : ''"
                            >
                                <span class="inline-flex items-center gap-2">
                                    <NavIcon :name="menu.icon" class="size-4 text-zinc-500" />
                                    {{ menu.title }}
                                    <span v-if="inactive(menu)" class="text-xs font-normal text-amber-600"
                                        >inactive</span
                                    >
                                </span>
                            </th>
                            <td v-for="action in actions" :key="action" class="px-3 py-2.5 text-center">
                                <input
                                    v-if="permissionFor(menu, action)"
                                    v-model="form.permission_ids"
                                    type="checkbox"
                                    :value="permissionFor(menu, action)!.id"
                                    :aria-label="permissionFor(menu, action)!.name"
                                    :title="permissionFor(menu, action)!.label"
                                    class="size-4 accent-zinc-900 dark:accent-zinc-400"
                                />
                            </td>
                        </tr>
                    </template>
                    <tr v-if="sections.length === 0">
                        <td :colspan="actions.length + 2" class="px-4 py-10 text-center text-zinc-500">
                            No permissions yet. Create them from the Permissions page.
                        </td>
                    </tr>
                </tbody>
            </table>
        </div>
        <InputError :message="form.errors.permission_ids" />
    </div>
</template>
