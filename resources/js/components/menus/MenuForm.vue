<script setup lang="ts">
import type { InertiaForm } from '@inertiajs/vue3';

import IconPicker from '@/components/menus/IconPicker.vue';
import Checkbox from '@/components/ui/Checkbox.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import InputError from '@/components/ui/InputError.vue';
import Select from '@/components/ui/Select.vue';
import TranslationFields from '@/components/ui/TranslationFields.vue';
import type { Menu } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t } = useI18n();

export interface MenuFormData {
    parent_id: number | null;
    key: string;
    title: string;
    title_translations: Record<string, string>;
    icon: string;
    path: string;
    sort_order: number;
    is_active: boolean;
    create_view_permission: boolean;
}

defineProps<{ form: InertiaForm<MenuFormData>; parents: Menu[]; editing?: boolean }>();
</script>

<template>
    <div class="grid gap-4 rounded-card border border-rule p-6 sm:grid-cols-2">
        <Field :label="t('Title')" for="title" :error="form.errors.title">
            <Input id="title" v-model="form.title" required maxlength="100" :invalid="!!form.errors.title" />
        </Field>
        <Field :label="t('Key')" for="key" :error="form.errors.key">
            <Input
                id="key"
                v-model="form.key"
                :required="!editing"
                :disabled="editing"
                :placeholder="t('e.g. reports')"
                :invalid="!!form.errors.key"
            />
            <template #hint>
                <span class="text-xs text-muted">{{
                    editing ? t('Fixed: permissions use it') : t('Prefixes permissions')
                }}</span>
            </template>
        </Field>
        <Field :label="t('Group')" for="parent_id" :error="form.errors.parent_id">
            <Select id="parent_id" v-model="form.parent_id">
                <option :value="null">{{ t('None (top level)') }}</option>
                <option v-for="parent in parents" :key="parent.id" :value="parent.id">{{ parent.title }}</option>
            </Select>
        </Field>
        <Field :label="t('Path')" for="path" :error="form.errors.path">
            <Input id="path" v-model="form.path" placeholder="/reports" :invalid="!!form.errors.path" />
            <template #hint>
                <span class="text-xs text-muted">{{
                    form.parent_id ? t('Required inside a group') : t('Blank makes a group')
                }}</span>
            </template>
        </Field>
        <TranslationFields
            id="title_translations"
            v-model="form.title_translations"
            field="title_translations"
            :label="t('Title')"
            :errors="form.errors as Record<string, string | undefined>"
            :maxlength="100"
        />
        <Field :label="t('Icon')" for="icon" :error="form.errors.icon">
            <IconPicker id="icon" v-model="form.icon" :invalid="!!form.errors.icon" />
        </Field>
        <Field :label="t('Sort order')" for="sort_order" :error="form.errors.sort_order">
            <Input id="sort_order" v-model.number="form.sort_order" type="number" min="0" />
        </Field>
        <div class="grid gap-1 sm:col-span-2">
            <label class="flex items-center gap-2 text-sm">
                <Checkbox v-model="form.is_active" />
                {{ t('Active (inactive menus are hidden and their permissions stop working)') }}
            </label>
            <InputError :message="form.errors.is_active" />
        </div>
        <label v-if="!editing && form.path" class="flex items-start gap-2 text-sm sm:col-span-2">
            <Checkbox v-model="form.create_view_permission" class="mt-0.5" />
            <span>
                {{ t('Create the view permission') }}
                <code class="measured text-xs">{{ form.key || 'key' }}.view</code>
                <span class="block text-xs text-muted">
                    {{
                        t(
                            'A page shows in the sidebar only for roles holding its view permission. Add other permissions from the Permissions page.',
                        )
                    }}
                </span>
            </span>
        </label>
    </div>
</template>
