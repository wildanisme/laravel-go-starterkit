<script setup lang="ts">
import type { InertiaForm } from '@inertiajs/vue3';

import Checkbox from '@/components/ui/Checkbox.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import InputError from '@/components/ui/InputError.vue';
import { useI18n } from '@/composables/useI18n';

export interface LanguageFormData {
    code: string;
    name: string;
    is_active: boolean;
    is_default: boolean;
    sort_order: number;
}

defineProps<{ form: InertiaForm<LanguageFormData>; editing?: boolean; wasDefault?: boolean }>();

const { t } = useI18n();
</script>

<template>
    <div class="grid gap-4 rounded-card border border-rule p-6 sm:grid-cols-2">
        <Field :label="t('Name')" for="name" :error="form.errors.name">
            <Input id="name" v-model="form.name" required maxlength="50" :invalid="!!form.errors.name" />
            <template #hint>
                <span class="text-xs text-muted">{{ t('In the language itself, like Bahasa Indonesia') }}</span>
            </template>
        </Field>
        <Field :label="t('Code')" for="code" :error="form.errors.code">
            <Input
                id="code"
                v-model="form.code"
                class="measured"
                :required="!editing"
                :disabled="editing"
                maxlength="3"
                placeholder="id"
                :invalid="!!form.errors.code"
            />
            <template #hint>
                <span class="text-xs text-muted">{{
                    editing ? t('Fixed: translations use it') : t('Two or three letters, like id or en')
                }}</span>
            </template>
        </Field>
        <Field :label="t('Sort order')" for="sort_order" :error="form.errors.sort_order">
            <Input id="sort_order" v-model.number="form.sort_order" type="number" min="0" max="1000" />
        </Field>
        <div class="grid content-end gap-3 sm:col-span-2">
            <label class="flex items-center gap-2 text-sm">
                <Checkbox v-model="form.is_active" :disabled="wasDefault" />
                {{ t('Active (people can choose it)') }}
            </label>
            <InputError :message="form.errors.is_active" />
            <label class="flex items-center gap-2 text-sm">
                <Checkbox v-model="form.is_default" :disabled="wasDefault" />
                {{ t('Default (for visitors who haven’t chosen, and for missing translations)') }}
            </label>
            <p v-if="wasDefault" class="text-xs text-muted">
                {{ t('To change the default, make another language the default.') }}
            </p>
            <InputError :message="form.errors.is_default" />
        </div>
    </div>
</template>
