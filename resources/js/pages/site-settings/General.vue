<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';

import SettingsTabs from '@/components/settings/SettingsTabs.vue';
import Button from '@/components/ui/Button.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import TranslationFields from '@/components/ui/TranslationFields.vue';
import { admin } from '@/composables/useAdmin';
import { useCan } from '@/composables/useCan';
import { useI18n } from '@/composables/useI18n';
import AppLayout from '@/layouts/AppLayout.vue';

export interface GeneralSettings {
    name: string;
    name_translations: Record<string, string> | null;
    tagline: string;
    tagline_translations: Record<string, string> | null;
    description: string;
    description_translations: Record<string, string> | null;
    email: string;
    phone: string;
    address: string;
}

const props = defineProps<{ general: GeneralSettings }>();

const { t } = useI18n();
const can = useCan();
const editable = can('site-settings.general');

const form = useForm({
    name: props.general.name,
    name_translations: { ...props.general.name_translations },
    tagline: props.general.tagline,
    tagline_translations: { ...props.general.tagline_translations },
    description: props.general.description,
    description_translations: { ...props.general.description_translations },
    email: props.general.email,
    phone: props.general.phone,
    address: props.general.address,
});

const errors = () => form.errors as Record<string, string | undefined>;
const textarea =
    'block w-full resize-y rounded-card border border-rule-2 bg-paper-3 px-3 py-2 text-md text-ink outline-none placeholder:text-muted hover:border-muted focus-visible:outline-2 focus-visible:-outline-offset-1 focus-visible:outline-focus disabled:cursor-not-allowed disabled:opacity-55 aria-invalid:border-bad sm:text-sm';
</script>

<template>
    <AppLayout :title="t('Site settings')">
        <SettingsTabs current="general" />

        <form class="grid max-w-3xl gap-6" @submit.prevent="form.put(admin('/site-settings/general'))">
            <fieldset :disabled="!editable" class="grid gap-4 rounded-card border border-rule p-6 sm:grid-cols-2">
                <legend class="sr-only">{{ t('Site') }}</legend>
                <Field :label="t('Site name')" for="name" :error="form.errors.name">
                    <Input id="name" v-model="form.name" required maxlength="100" :invalid="!!form.errors.name" />
                </Field>
                <Field :label="t('Tagline')" for="tagline" :error="form.errors.tagline">
                    <Input id="tagline" v-model="form.tagline" maxlength="150" :invalid="!!form.errors.tagline" />
                </Field>
                <Field
                    :label="t('Description')"
                    for="description"
                    :error="form.errors.description"
                    class="sm:col-span-2"
                >
                    <textarea
                        id="description"
                        v-model="form.description"
                        rows="3"
                        maxlength="300"
                        :aria-invalid="!!form.errors.description || undefined"
                        :class="textarea"
                    />
                    <template #hint>
                        <span class="text-xs text-muted">{{ t('Search engines show about 160 characters') }}</span>
                    </template>
                </Field>
                <TranslationFields
                    id="name_translations"
                    v-model="form.name_translations"
                    field="name_translations"
                    :label="t('Site name')"
                    :errors="errors()"
                    :maxlength="100"
                />
                <TranslationFields
                    id="tagline_translations"
                    v-model="form.tagline_translations"
                    field="tagline_translations"
                    :label="t('Tagline')"
                    :errors="errors()"
                    :maxlength="150"
                />
                <TranslationFields
                    id="description_translations"
                    v-model="form.description_translations"
                    field="description_translations"
                    :label="t('Description')"
                    :errors="errors()"
                    :maxlength="300"
                />
            </fieldset>

            <fieldset :disabled="!editable" class="grid gap-4 rounded-card border border-rule p-6 sm:grid-cols-2">
                <legend class="px-1 text-sm font-medium">{{ t('Contact') }}</legend>
                <Field :label="t('Email address')" for="email" :error="form.errors.email">
                    <Input id="email" v-model="form.email" type="email" :invalid="!!form.errors.email" />
                </Field>
                <Field :label="t('Phone')" for="phone" :error="form.errors.phone">
                    <Input id="phone" v-model="form.phone" type="tel" maxlength="30" :invalid="!!form.errors.phone" />
                </Field>
                <Field :label="t('Address')" for="address" :error="form.errors.address" class="sm:col-span-2">
                    <textarea
                        id="address"
                        v-model="form.address"
                        rows="2"
                        maxlength="300"
                        :aria-invalid="!!form.errors.address || undefined"
                        :class="textarea"
                    />
                </Field>
            </fieldset>

            <div v-if="editable" class="flex justify-end">
                <Button type="submit" :disabled="form.processing || !form.isDirty">{{ t('Save changes') }}</Button>
            </div>
        </form>
    </AppLayout>
</template>
