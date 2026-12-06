<script setup lang="ts">
import type { InertiaForm } from '@inertiajs/vue3';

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
    create_view_permission: boolean;
}

defineProps<{ form: InertiaForm<MenuFormData>; parents: Menu[]; editing?: boolean }>();
</script>

<template>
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
        <Field label="Group" for="parent_id" :error="form.errors.parent_id">
            <Select id="parent_id" v-model="form.parent_id">
                <option :value="null">None (top level)</option>
                <option v-for="parent in parents" :key="parent.id" :value="parent.id">{{ parent.title }}</option>
            </Select>
        </Field>
        <Field label="Path" for="path" :error="form.errors.path">
            <Input id="path" v-model="form.path" placeholder="/reports" :invalid="!!form.errors.path" />
            <template #hint>
                <span class="text-xs text-zinc-500">{{
                    form.parent_id ? 'Required inside a group' : 'Blank makes a group'
                }}</span>
            </template>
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
        <label v-if="!editing && form.path" class="flex items-start gap-2 text-sm sm:col-span-2">
            <Checkbox v-model="form.create_view_permission" class="mt-0.5" />
            <span>
                Create the <code class="font-mono text-xs">{{ form.key || 'key' }}.view</code> permission
                <span class="block text-xs text-zinc-500 dark:text-zinc-400">
                    A page shows in the sidebar only for roles holding its view permission. Add other permissions from
                    the Permissions page.
                </span>
            </span>
        </label>
    </div>
</template>
