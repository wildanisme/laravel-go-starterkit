<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';

import MediaPicker, { type MediaChoice } from '@/components/media/MediaPicker.vue';
import SettingsTabs from '@/components/settings/SettingsTabs.vue';
import Button from '@/components/ui/Button.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import { admin } from '@/composables/useAdmin';
import { useCan } from '@/composables/useCan';
import { useI18n } from '@/composables/useI18n';
import AppLayout from '@/layouts/AppLayout.vue';

const props = defineProps<{
    identity: {
        logo: MediaChoice | null;
        logo_dark: MediaChoice | null;
        favicon: MediaChoice | null;
        brand_color: string;
    };
}>();

const { t } = useI18n();
const can = useCan();
const editable = can('site-settings.identity');

const form = useForm({
    logo: props.identity.logo,
    logo_dark: props.identity.logo_dark,
    favicon: props.identity.favicon,
    brand_color: props.identity.brand_color,
});

const logos = ['image/png', 'image/jpeg', 'image/webp', 'image/gif'];
const favicons = ['image/png', 'image/x-icon', 'image/vnd.microsoft.icon'];

function save() {
    form.transform((data) => ({
        logo_id: data.logo?.id ?? null,
        logo_dark_id: data.logo_dark?.id ?? null,
        favicon_id: data.favicon?.id ?? null,
        brand_color: data.brand_color,
    })).put(admin('/site-settings/identity'), { preserveScroll: true });
}

const errors = () => form.errors as Record<string, string | undefined>;
</script>

<template>
    <AppLayout :title="t('Site settings')">
        <SettingsTabs current="identity" />

        <form class="grid max-w-3xl gap-6" @submit.prevent="save">
            <fieldset :disabled="!editable" class="grid gap-6 rounded-card border border-rule p-6 sm:grid-cols-2">
                <legend class="px-1 text-sm font-medium">{{ t('Logo') }}</legend>
                <MediaPicker
                    id="logo"
                    v-model="form.logo"
                    :label="t('Logo for light backgrounds')"
                    :hint="t('An image from the media library')"
                    :accept="logos"
                    :error="errors().logo_id"
                    :disabled="!editable"
                />
                <MediaPicker
                    id="logo_dark"
                    v-model="form.logo_dark"
                    :label="t('Logo for dark backgrounds')"
                    :hint="t('Blank uses the light one')"
                    :accept="logos"
                    :error="errors().logo_dark_id"
                    :disabled="!editable"
                    dark
                />
            </fieldset>

            <fieldset :disabled="!editable" class="grid gap-6 rounded-card border border-rule p-6 sm:grid-cols-2">
                <legend class="px-1 text-sm font-medium">{{ t('Browser and colour') }}</legend>
                <MediaPicker
                    id="favicon"
                    v-model="form.favicon"
                    :label="t('Favicon')"
                    :hint="t('A square PNG or ICO file')"
                    :accept="favicons"
                    :error="errors().favicon_id"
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
