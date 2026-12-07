<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';

import ImageField from '@/components/settings/ImageField.vue';
import SettingsTabs from '@/components/settings/SettingsTabs.vue';
import Button from '@/components/ui/Button.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import { admin } from '@/composables/useAdmin';
import { useCan } from '@/composables/useCan';
import { useI18n } from '@/composables/useI18n';
import AppLayout from '@/layouts/AppLayout.vue';

const props = defineProps<{
    identity: { logo: string; logo_dark: string; favicon: string; brand_color: string };
}>();

const { t } = useI18n();
const can = useCan();
const editable = can('site-settings.identity');

const form = useForm({
    logo: null as File | null,
    logo_dark: null as File | null,
    favicon: null as File | null,
    remove_logo: false,
    remove_logo_dark: false,
    remove_favicon: false,
    brand_color: props.identity.brand_color,
});

function save() {
    form.post(admin('/site-settings/identity'), {
        forceFormData: true,
        preserveScroll: true,
        onSuccess: () =>
            form.reset('logo', 'logo_dark', 'favicon', 'remove_logo', 'remove_logo_dark', 'remove_favicon'),
    });
}
</script>

<template>
    <AppLayout :title="t('Site settings')">
        <SettingsTabs current="identity" />

        <form class="grid max-w-3xl gap-6" @submit.prevent="save">
            <fieldset :disabled="!editable" class="grid gap-6 rounded-card border border-rule p-6 sm:grid-cols-2">
                <legend class="px-1 text-sm font-medium">{{ t('Logo') }}</legend>
                <ImageField
                    id="logo"
                    v-model:file="form.logo"
                    v-model:removed="form.remove_logo"
                    :label="t('Logo for light backgrounds')"
                    :hint="t('PNG, JPG or WebP, up to 2 MB')"
                    accept="image/png,image/jpeg,image/webp"
                    :current="identity.logo"
                    :error="form.errors.logo"
                    :disabled="!editable"
                />
                <ImageField
                    id="logo_dark"
                    v-model:file="form.logo_dark"
                    v-model:removed="form.remove_logo_dark"
                    :label="t('Logo for dark backgrounds')"
                    :hint="t('Blank uses the light one')"
                    accept="image/png,image/jpeg,image/webp"
                    :current="identity.logo_dark"
                    :error="form.errors.logo_dark"
                    :disabled="!editable"
                    dark
                />
            </fieldset>

            <fieldset :disabled="!editable" class="grid gap-6 rounded-card border border-rule p-6 sm:grid-cols-2">
                <legend class="px-1 text-sm font-medium">{{ t('Browser and colour') }}</legend>
                <ImageField
                    id="favicon"
                    v-model:file="form.favicon"
                    v-model:removed="form.remove_favicon"
                    :label="t('Favicon')"
                    :hint="t('Square PNG or ICO, up to 512 KB')"
                    accept="image/png,image/x-icon,.ico"
                    :current="identity.favicon"
                    :error="form.errors.favicon"
                    :disabled="!editable"
                />
                <Field :label="t('Brand colour')" for="brand_color" :error="form.errors.brand_color">
                    <div class="flex items-center gap-2">
                        <input
                            type="color"
                            :value="form.brand_color || '#b7791f'"
                            :aria-label="t('Pick the brand colour')"
                            class="h-9 w-12 shrink-0 cursor-pointer rounded-chip border border-rule-2 bg-paper-3 p-1 focus-visible:outline-2 focus-visible:outline-focus disabled:cursor-not-allowed"
                            @input="form.brand_color = ($event.target as HTMLInputElement).value"
                        />
                        <Input
                            id="brand_color"
                            v-model="form.brand_color"
                            placeholder="#1d4ed8"
                            maxlength="7"
                            class="w-32"
                            :invalid="!!form.errors.brand_color"
                        />
                        <Button
                            v-if="form.brand_color"
                            variant="ghost"
                            size="sm"
                            :disabled="!editable"
                            @click="form.brand_color = ''"
                        >
                            {{ t('Use the theme’s colour') }}
                        </Button>
                    </div>
                    <template #hint>
                        <span class="text-xs text-muted">{{
                            t(
                                'Buttons, links and highlights use it, made lighter or darker where text needs it to stay readable',
                            )
                        }}</span>
                    </template>
                </Field>
            </fieldset>

            <div v-if="editable" class="flex justify-end">
                <Button type="submit" :disabled="form.processing || !form.isDirty">{{ t('Save changes') }}</Button>
            </div>
        </form>
    </AppLayout>
</template>
