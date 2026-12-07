<script setup lang="ts">
import type { InertiaForm } from '@inertiajs/vue3';

import Checkbox from '@/components/ui/Checkbox.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import Select from '@/components/ui/Select.vue';
import TranslationFields from '@/components/ui/TranslationFields.vue';
import { useI18n } from '@/composables/useI18n';
import type { PublicMenuItem } from '@/types';

export interface ItemFormData {
    parent_id: number | null;
    label: string;
    label_translations: Record<string, string>;
    url: string;
    sort_order: number;
    is_active: boolean;
}

defineProps<{ form: InertiaForm<ItemFormData>; parents: PublicMenuItem[] }>();

const { t } = useI18n();
const example = { url: 'https://…' };
</script>

<template>
    <div class="grid gap-4 rounded-card border border-rule p-6 sm:grid-cols-2">
        <Field :label="t('Label')" for="label" :error="form.errors.label">
            <Input id="label" v-model="form.label" required maxlength="100" :invalid="!!form.errors.label" />
        </Field>
        <Field :label="t('Link')" for="url" :error="form.errors.url">
            <Input
                id="url"
                v-model="form.url"
                required
                maxlength="500"
                placeholder="/about"
                :invalid="!!form.errors.url"
            />
            <template #hint>
                <span class="text-xs text-muted">{{
                    t('A path on this site, or an address starting with :example', { example: example.url })
                }}</span>
            </template>
        </Field>
        <TranslationFields
            id="label_translations"
            v-model="form.label_translations"
            field="label_translations"
            :label="t('Label')"
            :errors="form.errors as Record<string, string | undefined>"
            :maxlength="100"
        />
        <Field :label="t('Parent item')" for="parent_id" :error="form.errors.parent_id">
            <Select id="parent_id" v-model="form.parent_id">
                <option :value="null">{{ t('None (top level)') }}</option>
                <option v-for="parent in parents" :key="parent.id" :value="parent.id">{{ parent.label }}</option>
            </Select>
        </Field>
        <Field :label="t('Sort order')" for="sort_order" :error="form.errors.sort_order">
            <Input id="sort_order" v-model.number="form.sort_order" type="number" min="0" max="100000" />
        </Field>
        <label class="flex items-center gap-2 text-sm sm:col-span-2">
            <Checkbox v-model="form.is_active" />
            {{ t('Active (shown on the public site)') }}
        </label>
    </div>
</template>
