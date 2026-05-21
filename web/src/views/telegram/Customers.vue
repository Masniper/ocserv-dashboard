<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import {
    TelegramAPI,
    type TelegramCustomer,
    type TelegramRequestModel,
    type TelegramPackage
} from '@/api/telegram';
import { OcservUsersGetSortEnum } from '@/api';
import { useSnackbarStore } from '@/stores/snackbar';
import UiParentCard from '@/components/shared/UiParentCard.vue';
import type { Meta } from '@/types/metaTypes/MetaType';

const { t } = useI18n();
const snackbar = useSnackbarStore();

const loading = ref(false);
const customers = ref<TelegramCustomer[]>([]);
const search = ref('');

const historyOpen = ref(false);
const historyLoading = ref(false);
const selectedCustomer = ref<TelegramCustomer | null>(null);
const historyItems = ref<TelegramRequestModel[]>([]);
const historyMeta = reactive<Meta>({
    page: 1,
    size: 10,
    sort: OcservUsersGetSortEnum.DESC,
    total_records: 0
});
const packages = ref<TelegramPackage[]>([]);

const displayTelegram = (c: TelegramCustomer): string => {
    const u = (c.telegram_username || '').trim();
    if (u) return `@${u}`;
    return String(c.chat_id);
};

const filteredCustomers = computed(() => {
    const q = search.value.trim().toLowerCase();
    if (!q) return customers.value;
    return customers.value.filter((c) => {
        if (displayTelegram(c).toLowerCase().includes(q)) return true;
        if (String(c.chat_id).includes(q)) return true;
        return c.vpn_accounts.some((a) => a.username.toLowerCase().includes(q));
    });
});

const loadCustomers = async () => {
    loading.value = true;
    try {
        const res = await TelegramAPI.listCustomers();
        customers.value = res.data || [];
    } catch {
        snackbar.show({ id: 1, message: t('UNKNOWN_ERROR'), color: 'error', timeout: 4000 });
    } finally {
        loading.value = false;
    }
};

const loadHistory = async () => {
    if (!selectedCustomer.value) return;
    historyLoading.value = true;
    try {
        const res = await TelegramAPI.listRequests({
            chat_id: selectedCustomer.value.chat_id,
            page: historyMeta.page,
            size: historyMeta.size,
            sort: 'DESC',
            order: 'created_at'
        });
        historyItems.value = res.data.result || [];
        Object.assign(historyMeta, res.data.meta);
    } finally {
        historyLoading.value = false;
    }
};

const openHistory = async (c: TelegramCustomer) => {
    selectedCustomer.value = c;
    historyMeta.page = 1;
    historyOpen.value = true;
    await loadHistory();
};

const closeHistory = () => {
    historyOpen.value = false;
    selectedCustomer.value = null;
    historyItems.value = [];
};

const findPackageTitle = (id?: number): string => {
    if (!id) return '—';
    const p = packages.value.find((p) => p.id === id);
    return p ? p.title : `#${id}`;
};

const vpnSubtitle = (c: TelegramCustomer): string =>
    c.vpn_accounts.length
        ? c.vpn_accounts.map((a) => a.username).join(', ')
        : '—';

const historyPages = computed(() =>
    Math.max(1, Math.ceil(historyMeta.total_records / historyMeta.size))
);

const onHistoryPageChange = async (page: number) => {
    historyMeta.page = page;
    await loadHistory();
};

onMounted(async () => {
    const pkgRes = await TelegramAPI.listPackages(true);
    packages.value = pkgRes.data;
    await loadCustomers();
});
</script>

<template>
    <v-row>
        <v-col cols="12">
            <UiParentCard :title="t('TELEGRAM_CUSTOMERS')">
                <v-progress-linear :active="loading" indeterminate color="primary" class="mb-3" />

                <v-text-field
                    v-model="search"
                    :label="t('SEARCH')"
                    prepend-inner-icon="mdi-magnify"
                    variant="outlined"
                    density="comfortable"
                    clearable
                    hide-details
                    class="mb-4 px-md-15"
                />

                <v-table v-if="filteredCustomers.length" density="comfortable" class="px-md-15">
                    <thead>
                        <tr class="text-capitalize bg-lightprimary">
                            <th class="text-left">{{ t('TELEGRAM_REQUEST_CONTACT') }}</th>
                            <th class="text-left">{{ t('TELEGRAM_CUSTOMER_VPN_ACCOUNTS') }}</th>
                            <th class="text-left">{{ t('TELEGRAM_CUSTOMER_REQUEST_COUNT') }}</th>
                            <th class="text-left">{{ t('TELEGRAM_CUSTOMER_LAST_REQUEST') }}</th>
                            <th class="text-left">{{ t('ACTION') }}</th>
                        </tr>
                    </thead>
                    <tbody>
                        <tr v-for="c in filteredCustomers" :key="c.chat_id">
                            <td>
                                <div class="font-weight-medium">{{ displayTelegram(c) }}</div>
                                <div class="text-caption text-grey">chat {{ c.chat_id }}</div>
                            </td>
                            <td>
                                <div
                                    v-for="(a, idx) in c.vpn_accounts"
                                    :key="a.uid || a.username || idx"
                                    class="mb-1"
                                >
                                    <router-link
                                        v-if="a.uid"
                                        :to="`/ocserv/management/users/${a.uid}`"
                                        class="text-primary font-weight-medium"
                                    >
                                        {{ a.username }}
                                    </router-link>
                                    <span v-else class="font-weight-medium">{{ a.username }}</span>
                                </div>
                                <span v-if="!c.vpn_accounts.length" class="text-grey">—</span>
                            </td>
                            <td>{{ c.request_count }}</td>
                            <td>
                                {{
                                    c.last_request_at
                                        ? new Date(c.last_request_at).toLocaleString()
                                        : '—'
                                }}
                            </td>
                            <td>
                                <v-btn
                                    size="small"
                                    color="primary"
                                    variant="tonal"
                                    @click="openHistory(c)"
                                >
                                    {{ t('TELEGRAM_CUSTOMER_HISTORY') }}
                                </v-btn>
                            </td>
                        </tr>
                    </tbody>
                </v-table>

                <div v-else-if="!loading" class="text-grey pa-4 px-md-15">
                    {{ t('TELEGRAM_CUSTOMERS_EMPTY') }}
                </div>
            </UiParentCard>
        </v-col>
    </v-row>

    <v-dialog v-model="historyOpen" max-width="900" scrollable @click:outside="closeHistory">
        <v-card v-if="selectedCustomer">
            <v-card-title class="d-flex flex-column align-start pa-4">
                <span class="text-h6">{{ t('TELEGRAM_CUSTOMER_HISTORY') }}</span>
                <span class="text-subtitle-1 text-primary">{{ displayTelegram(selectedCustomer) }}</span>
                <span class="text-caption text-grey">
                    {{ t('TELEGRAM_CUSTOMER_VPN_ACCOUNTS') }}: {{ vpnSubtitle(selectedCustomer) }}
                </span>
            </v-card-title>
            <v-divider />
            <v-card-text>
                <v-progress-linear :active="historyLoading" indeterminate color="primary" class="mb-2" />
                <v-table v-if="historyItems.length" density="compact">
                    <thead>
                        <tr class="bg-lightprimary">
                            <th>#</th>
                            <th>{{ t('TYPE') }}</th>
                            <th>{{ t('PACKAGE') }}</th>
                            <th>{{ t('STATUS') }}</th>
                            <th>{{ t('CREATED_AT') }}</th>
                        </tr>
                    </thead>
                    <tbody>
                        <tr v-for="r in historyItems" :key="r.id">
                            <td>{{ r.id }}</td>
                            <td class="text-uppercase">{{ r.type }}</td>
                            <td>{{ findPackageTitle(r.package_id) }}</td>
                            <td>{{ r.status }}</td>
                            <td>{{ new Date(r.created_at).toLocaleString() }}</td>
                        </tr>
                    </tbody>
                </v-table>
                <div v-else-if="!historyLoading" class="text-grey py-4">
                    {{ t('TELEGRAM_CUSTOMER_NO_HISTORY') }}
                </div>
                <v-pagination
                    v-if="historyMeta.total_records > historyMeta.size"
                    :model-value="historyMeta.page"
                    :length="historyPages"
                    class="mt-3"
                    @update:model-value="onHistoryPageChange"
                />
            </v-card-text>
            <v-card-actions>
                <v-spacer />
                <v-btn variant="text" @click="closeHistory">{{ t('CLOSE') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>
