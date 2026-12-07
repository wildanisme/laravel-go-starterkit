<script setup lang="ts">
import { useForm } from '@inertiajs/vue3';

import SettingsTabs from '@/components/settings/SettingsTabs.vue';
import Button from '@/components/ui/Button.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import { admin } from '@/composables/useAdmin';
import { useCan } from '@/composables/useCan';
import { useI18n } from '@/composables/useI18n';
import AppLayout from '@/layouts/AppLayout.vue';

const props = defineProps<{ links: Record<string, string>; networks: string[] }>();

const { t } = useI18n();
const can = useCan();
const editable = can('site-settings.social');

const names: Record<string, string> = {
    facebook: 'Facebook',
    instagram: 'Instagram',
    x: 'X',
    youtube: 'YouTube',
    tiktok: 'TikTok',
    linkedin: 'LinkedIn',
    whatsapp: 'WhatsApp',
};
const examples: Record<string, string> = {
    facebook: 'https://facebook.com/…',
    instagram: 'https://instagram.com/…',
    x: 'https://x.com/…',
    youtube: 'https://youtube.com/@…',
    tiktok: 'https://tiktok.com/@…',
    linkedin: 'https://linkedin.com/company/…',
    whatsapp: 'https://wa.me/62…',
};

const form = useForm(Object.fromEntries(props.networks.map((network) => [network, props.links[network] ?? ''])));
const errors = () => form.errors as Record<string, string | undefined>;
</script>

<template>
    <AppLayout :title="t('Site settings')">
        <SettingsTabs current="social" />

        <form
            class="grid max-w-3xl gap-6"
            @submit.prevent="form.put(admin('/site-settings/social'), { preserveScroll: true })"
        >
            <fieldset :disabled="!editable" class="grid gap-4 rounded-card border border-rule p-6 sm:grid-cols-2">
                <legend class="px-1 text-sm font-medium">{{ t('Accounts') }}</legend>
                <p class="text-sm text-muted sm:col-span-2">
                    {{ t('Leave a network blank if the site has no account there.') }}
                </p>
                <Field
                    v-for="network in networks"
                    :key="network"
                    :label="names[network] ?? network"
                    :for="network"
                    :error="errors()[network]"
                >
                    <Input
                        :id="network"
                        v-model="form[network]"
                        type="url"
                        :placeholder="examples[network]"
                        :invalid="!!errors()[network]"
                    />
                </Field>
            </fieldset>

            <div v-if="editable" class="flex justify-end">
                <Button type="submit" :disabled="form.processing || !form.isDirty">{{ t('Save changes') }}</Button>
            </div>
        </form>
    </AppLayout>
</template>
