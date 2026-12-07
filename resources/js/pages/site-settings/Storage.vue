<script setup lang="ts">
import { router, useForm } from '@inertiajs/vue3';
import { Cloud, HardDrive } from 'lucide-vue-next';
import { ref } from 'vue';

import SettingsTabs from '@/components/settings/SettingsTabs.vue';
import Button from '@/components/ui/Button.vue';
import Checkbox from '@/components/ui/Checkbox.vue';
import ConfirmDialog from '@/components/ui/ConfirmDialog.vue';
import Field from '@/components/ui/Field.vue';
import Input from '@/components/ui/Input.vue';
import { admin } from '@/composables/useAdmin';
import { useCan } from '@/composables/useCan';
import { useI18n } from '@/composables/useI18n';
import AppLayout from '@/layouts/AppLayout.vue';

interface StorageSettings {
    enabled: boolean;
    endpoint: string;
    region: string;
    bucket: string;
    access_key: string;
    has_secret: boolean;
    path_style: boolean;
    url: string;
    private: boolean;
}

const props = defineProps<{ storage: StorageSettings }>();

const examples = { endpoint: 'https://s3.example.com', url: 'https://cdn.example.com' };

const { t } = useI18n();
const can = useCan();
const editable = can('site-settings.storage');

const form = useForm({
    endpoint: props.storage.endpoint,
    region: props.storage.region,
    bucket: props.storage.bucket,
    access_key: props.storage.access_key,
    secret_key: '',
    path_style: props.storage.path_style,
    url: props.storage.url,
    private: props.storage.private,
});

function save() {
    form.put(admin('/site-settings/storage'), { preserveScroll: true, onSuccess: () => form.reset('secret_key') });
}

const confirming = ref(false);
const stopping = ref(false);

function stop() {
    router.delete(admin('/site-settings/storage'), {
        onStart: () => (stopping.value = true),
        onFinish: () => {
            stopping.value = false;
            confirming.value = false;
        },
    });
}
</script>

<template>
    <AppLayout :title="t('Site settings')">
        <SettingsTabs current="storage" />

        <div class="grid max-w-3xl gap-6">
            <div role="status" class="flex items-start gap-3 rounded-card border border-rule bg-paper-2 p-4 text-sm">
                <Cloud v-if="storage.enabled" class="mt-0.5 size-5 shrink-0 text-ok" aria-hidden="true" />
                <HardDrive v-else class="mt-0.5 size-5 shrink-0 text-muted" aria-hidden="true" />
                <div class="min-w-0">
                    <p class="font-medium">
                        {{
                            storage.enabled
                                ? t('New uploads go to the :bucket bucket.', { bucket: storage.bucket })
                                : t('New uploads go to this server’s disk.')
                        }}
                    </p>
                    <p class="text-muted">
                        {{
                            storage.enabled
                                ? t('Files uploaded earlier stay where they were stored.')
                                : t(
                                      'Connect an S3-compatible bucket, such as Amazon S3, MinIO, Cloudflare R2, DigitalOcean Spaces or Wasabi, to store them there instead.',
                                  )
                        }}
                    </p>
                </div>
            </div>

            <form class="grid gap-6" @submit.prevent="save">
                <fieldset :disabled="!editable" class="grid gap-4 rounded-card border border-rule p-6 sm:grid-cols-2">
                    <legend class="px-1 text-sm font-medium">{{ t('S3-compatible bucket') }}</legend>
                    <Field :label="t('Endpoint')" for="endpoint" :error="form.errors.endpoint" class="sm:col-span-2">
                        <Input
                            id="endpoint"
                            v-model="form.endpoint"
                            type="url"
                            :placeholder="examples.endpoint"
                            class="measured"
                            :invalid="!!form.errors.endpoint"
                        />
                        <template #hint>
                            <span class="text-xs text-muted">{{ t('Blank for Amazon S3') }}</span>
                        </template>
                    </Field>
                    <Field :label="t('Bucket')" for="bucket" :error="form.errors.bucket">
                        <Input
                            id="bucket"
                            v-model="form.bucket"
                            required
                            class="measured"
                            :invalid="!!form.errors.bucket"
                        />
                    </Field>
                    <Field :label="t('Region')" for="region" :error="form.errors.region">
                        <Input id="region" v-model="form.region" placeholder="us-east-1" class="measured" />
                        <template #hint>
                            <span class="text-xs text-muted">{{ t('auto for Cloudflare R2') }}</span>
                        </template>
                    </Field>
                    <Field :label="t('Access key')" for="access_key" :error="form.errors.access_key">
                        <Input
                            id="access_key"
                            v-model="form.access_key"
                            required
                            autocomplete="off"
                            class="measured"
                            :invalid="!!form.errors.access_key"
                        />
                    </Field>
                    <Field :label="t('Secret key')" for="secret_key" :error="form.errors.secret_key">
                        <Input
                            id="secret_key"
                            v-model="form.secret_key"
                            type="password"
                            autocomplete="new-password"
                            :required="!storage.has_secret"
                            :placeholder="storage.has_secret ? t('Saved. Leave blank to keep it.') : ''"
                            :invalid="!!form.errors.secret_key"
                        />
                    </Field>
                    <Field :label="t('Public URL')" for="url" :error="form.errors.url" class="sm:col-span-2">
                        <Input
                            id="url"
                            v-model="form.url"
                            type="url"
                            :placeholder="examples.url"
                            class="measured"
                            :invalid="!!form.errors.url"
                        />
                        <template #hint>
                            <span class="text-xs text-muted">{{
                                t('Optional, such as a CDN in front of the bucket')
                            }}</span>
                        </template>
                    </Field>
                    <div class="grid gap-3 sm:col-span-2">
                        <label class="flex items-start gap-2 text-sm">
                            <Checkbox v-model="form.path_style" class="mt-0.5" />
                            <span>
                                {{ t('Path-style addresses') }}
                                <span class="block text-xs text-muted">{{
                                    t('Needed by MinIO and some other providers')
                                }}</span>
                            </span>
                        </label>
                        <label class="flex items-start gap-2 text-sm">
                            <Checkbox v-model="form.private" class="mt-0.5" />
                            <span>
                                {{ t('Private bucket') }}
                                <span class="block text-xs text-muted">{{
                                    t(
                                        'Files are shown through links that expire, so the bucket can stay closed to the public',
                                    )
                                }}</span>
                            </span>
                        </label>
                    </div>
                </fieldset>

                <div v-if="editable" class="flex flex-wrap justify-end gap-2">
                    <Button v-if="storage.enabled" variant="ghost" class="text-bad" @click="confirming = true">
                        {{ t('Stop using the bucket') }}
                    </Button>
                    <Button type="submit" :disabled="form.processing">
                        {{ form.processing ? t('Testing the connection…') : t('Test and save') }}
                    </Button>
                </div>
            </form>
        </div>

        <ConfirmDialog
            :open="confirming"
            :title="t('Stop using the bucket?')"
            :description="
                t(
                    'New uploads go to this server’s disk again, and the keys are forgotten. Files already in the bucket stay there and keep working only while the bucket is connected.',
                )
            "
            :confirm-label="t('Stop using the bucket')"
            :processing="stopping"
            @confirm="stop"
            @cancel="confirming = false"
        />
    </AppLayout>
</template>
