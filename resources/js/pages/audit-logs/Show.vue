<script setup lang="ts">
import { admin } from '@/composables/useAdmin';
import { ArrowLeft } from 'lucide-vue-next';
import { computed } from 'vue';

import Badge from '@/components/ui/Badge.vue';
import Button from '@/components/ui/Button.vue';
import { eventTone, formatDateTime } from '@/composables/useFormat';
import AppLayout from '@/layouts/AppLayout.vue';
import type { AuditLog } from '@/types';
import { useI18n } from '@/composables/useI18n';

const { t, locale } = useI18n();

const props = defineProps<{ log: AuditLog }>();

const changes = computed(() => {
    const before = props.log.old_values ?? {};
    const after = props.log.new_values ?? {};
    const keys = [...new Set([...Object.keys(before), ...Object.keys(after)])].sort();

    return keys.map((key) => ({
        key,
        before: key in before ? show(before[key]) : null,
        after: key in after ? show(after[key]) : null,
    }));
});

function show(value: unknown): string {
    if (value === null) return 'null';
    if (typeof value === 'string') return value;

    return JSON.stringify(value);
}
</script>

<template>
    <AppLayout :title="t('Audit log #:id', { id: log.id })">
        <template #actions>
            <Button variant="secondary" :href="admin('/audit-logs')">
                <ArrowLeft class="size-4" aria-hidden="true" />
                {{ t('Back') }}
            </Button>
        </template>

        <div class="grid max-w-5xl gap-6">
            <dl class="grid gap-4 rounded-card border border-rule p-6 text-sm sm:grid-cols-3">
                <div>
                    <dt class="text-muted">{{ t('Event') }}</dt>
                    <dd class="mt-1"><Badge :tone="eventTone(log.event)">{{ log.event }}</Badge></dd>
                </div>
                <div>
                    <dt class="text-muted">{{ t('Subject') }}</dt>
                    <dd class="mt-1 measured text-xs">
                        {{ log.auditable_type ? `${log.auditable_type} #${log.auditable_id}` : t('None') }}
                    </dd>
                </div>
                <div>
                    <dt class="text-muted">{{ t('When') }}</dt>
                    <dd class="measured mt-1 text-xs">
                        <time :datetime="log.created_at">{{ formatDateTime(log.created_at, locale) }}</time>
                    </dd>
                </div>
                <div>
                    <dt class="text-muted">{{ t('User') }}</dt>
                    <dd class="mt-1">{{ log.user ? `${log.user.name} (${log.user.email})` : t('System') }}</dd>
                </div>
                <div v-if="log.impersonator_id">
                    <dt class="text-muted">{{ t('Impersonated by') }}</dt>
                    <dd class="mt-1">
                        {{
                            log.impersonator
                                ? `${log.impersonator.name} (${log.impersonator.email})`
                                : t('A deleted account')
                        }}
                    </dd>
                </div>
                <div>
                    <dt class="text-muted">{{ t('IP address') }}</dt>
                    <dd class="mt-1 measured text-xs">{{ log.ip_address ?? t('Not recorded') }}</dd>
                </div>
                <div>
                    <dt class="text-muted">{{ t('User agent') }}</dt>
                    <dd class="mt-1 text-xs break-words text-muted">
                        {{ log.user_agent ?? t('Not recorded') }}
                    </dd>
                </div>
            </dl>

            <div class="overflow-x-auto">
                <table class="w-full text-left text-sm">
                    <thead class="border-b border-rule-2 text-sm text-muted">
                        <tr>
                            <th scope="col" class="px-3 py-3 font-medium">{{ t('Field') }}</th>
                            <th scope="col" class="px-3 py-3 font-medium">{{ t('Before') }}</th>
                            <th scope="col" class="px-3 py-3 font-medium">{{ t('After') }}</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-rule measured text-xs">
                        <tr v-for="change in changes" :key="change.key">
                            <th scope="row" class="px-3 py-3 font-medium">{{ change.key }}</th>
                            <td class="px-3 py-3 break-all">
                                <span v-if="change.before !== null" class="rounded-chip bg-bad-soft px-1 text-bad">
                                    {{ change.before }}
                                </span>
                                <span v-else class="font-sans text-muted">{{ t('Empty') }}</span>
                            </td>
                            <td class="px-3 py-3 break-all">
                                <span v-if="change.after !== null" class="rounded-chip bg-ok-soft px-1 text-ok">
                                    {{ change.after }}
                                </span>
                                <span v-else class="font-sans text-muted">{{ t('Empty') }}</span>
                            </td>
                        </tr>
                        <tr v-if="changes.length === 0">
                            <td colspan="3" class="px-3 py-10 text-center font-sans text-sm text-muted">
                                {{ t('This event recorded no field values.') }}
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>
        </div>
    </AppLayout>
</template>
