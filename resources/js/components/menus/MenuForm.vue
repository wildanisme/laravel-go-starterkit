<script setup lang="ts">
import type { InertiaForm } from '@inertiajs/vue3';
import { X } from 'lucide-vue-next';
import { ref } from 'vue';

import NavIcon, { navIcons } from '@/components/NavIcon.vue';
import Checkbox from '@/components/ui/Checkbox.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import InputError from '@/components/ui/InputError.vue';
import Select from '@/components/ui/Select.vue';
import type { Menu } from '@/types';

export interface MenuFormData {
    parent_id: number | null;
    key: string;
    title: string;
    icon: string;
    path: string;
    sort_order: number;
    is_active: boolean;
    actions: string[];
}

const props = defineProps<{ form: InertiaForm<MenuFormData>; parents: Menu[]; editing?: boolean }>();

const presets: Record<string, string[]> = {
    'View only': ['view'],
    CRUD: ['view', 'create', 'update', 'delete'],
    'CRUD + trash': ['view', 'create', 'update', 'soft-delete', 'restore', 'delete'],
};
const suggestions = ['view', 'create', 'update', 'soft-delete', 'restore', 'delete', 'export', 'import'];
const custom = ref('');

/* eslint-disable vue/no-mutating-props */
function toggle(action: string) {
    props.form.actions = props.form.actions.includes(action)
        ? props.form.actions.filter((item) => item !== action)
        : [...props.form.actions, action];
}

function addCustom() {
    const action = custom.value.trim().toLowerCase().replace(/\s+/g, '-');
    if (action && !props.form.actions.includes(action)) props.form.actions = [...props.form.actions, action];
    custom.value = '';
}
/* eslint-enable vue/no-mutating-props */

function actionError(index: number): string | undefined {
    return (props.form.errors as Record<string, string | undefined>)[`actions.${index}`];
}
</script>

<template>
    <div class="grid gap-6">
        <div
            class="grid gap-4 rounded-xl border border-zinc-200 bg-white p-6 sm:grid-cols-2 dark:border-zinc-800 dark:bg-zinc-900"
        >
            <Field label="Title" for="title" :error="form.errors.title">
                <Input id="title" v-model="form.title" required :invalid="!!form.errors.title" />
            </Field>
            <Field label="Key" for="key" :error="form.errors.key">
                <Input
                    id="key"
                    v-model="form.key"
                    :required="!editing"
                    :disabled="editing"
                    placeholder="e.g. reports"
                    :invalid="!!form.errors.key"
                />
                <template #hint>
                    <span class="text-xs text-zinc-500">{{
                        editing ? 'Fixed: permissions use it' : 'Prefixes permissions'
                    }}</span>
                </template>
            </Field>
            <Field label="Parent" for="parent_id" :error="form.errors.parent_id">
                <Select id="parent_id" v-model="form.parent_id">
                    <option :value="null">None (top level)</option>
                    <option v-for="parent in parents" :key="parent.id" :value="parent.id">{{ parent.title }}</option>
                </Select>
            </Field>
            <Field label="Path" for="path" :error="form.errors.path">
                <Input id="path" v-model="form.path" placeholder="/reports" :invalid="!!form.errors.path" />
                <template #hint><span class="text-xs text-zinc-500">Leave blank for a group</span></template>
            </Field>
            <Field label="Icon" for="icon" :error="form.errors.icon">
                <div class="flex items-center gap-2">
                    <span
                        class="grid size-10 shrink-0 place-items-center rounded-md border border-zinc-300 dark:border-zinc-700"
                    >
                        <NavIcon :name="form.icon || null" class="size-4" />
                    </span>
                    <Select id="icon" v-model="form.icon">
                        <option value="">None</option>
                        <option v-for="name in Object.keys(navIcons)" :key="name" :value="name">{{ name }}</option>
                    </Select>
                </div>
            </Field>
            <Field label="Sort order" for="sort_order" :error="form.errors.sort_order">
                <Input id="sort_order" v-model.number="form.sort_order" type="number" min="0" />
            </Field>
            <div class="grid gap-1 sm:col-span-2">
                <label class="flex items-center gap-2 text-sm">
                    <Checkbox v-model="form.is_active" />
                    Active — inactive menus are hidden and their permissions stop working
                </label>
                <InputError :message="form.errors.is_active" />
            </div>
        </div>

        <fieldset
            class="grid gap-4 rounded-xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900"
        >
            <legend class="sr-only">Actions</legend>
            <div class="flex flex-wrap items-center justify-between gap-2">
                <div>
                    <h2 class="text-sm font-medium">Actions</h2>
                    <p class="text-xs text-zinc-500 dark:text-zinc-400">
                        Each action becomes a permission named
                        <code class="font-mono">{{ form.key || 'key' }}.&lt;action&gt;</code>. Removing an action
                        deletes its permission from every role.
                    </p>
                </div>
                <div class="flex gap-1">
                    <button
                        v-for="(actions, label) in presets"
                        :key="label"
                        type="button"
                        class="rounded-md border border-zinc-200 px-2 py-1 text-xs hover:bg-zinc-50 dark:border-zinc-700 dark:hover:bg-zinc-800"
                        @click="form.actions = [...actions]"
                    >
                        {{ label }}
                    </button>
                </div>
            </div>
            <div class="flex flex-wrap gap-2">
                <label
                    v-for="action in [...new Set([...suggestions, ...form.actions])]"
                    :key="action"
                    class="flex items-center gap-2 rounded-md border border-zinc-200 px-3 py-1.5 text-sm dark:border-zinc-800"
                >
                    <input
                        type="checkbox"
                        :checked="form.actions.includes(action)"
                        class="size-4 accent-zinc-900 dark:accent-white"
                        @change="toggle(action)"
                    />
                    <span class="font-mono text-xs">{{ action }}</span>
                </label>
            </div>
            <div class="flex max-w-sm gap-2">
                <Input v-model="custom" placeholder="Custom action, e.g. approve" @keydown.enter.prevent="addCustom" />
                <button
                    type="button"
                    class="rounded-md border border-zinc-300 px-3 text-sm hover:bg-zinc-50 dark:border-zinc-700 dark:hover:bg-zinc-800"
                    @click="addCustom"
                >
                    Add
                </button>
            </div>
            <InputError :message="form.errors.actions" />
            <template v-for="(action, index) in form.actions" :key="action">
                <p v-if="actionError(index)" class="flex items-center gap-1 text-sm text-red-600">
                    <X class="size-3.5" aria-hidden="true" />
                    {{ action }}: {{ actionError(index) }}
                </p>
            </template>
        </fieldset>
    </div>
</template>
