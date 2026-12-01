<script setup lang="ts">
import { useI18n } from "vue-i18n";

import DashboardLayout from "@/components/DashboardLayout.vue";
import DashboardHomeOverview from "@/components/dashboard/DashboardHomeOverview.vue";
import DashboardHomeStatistics from "@/components/dashboard/DashboardHomeStatistics.vue";
import OcservStatistics from "@/components/dashboard/OcservStatistics.vue";
import SystemUsage from "@/components/dashboard/SystemUsage.vue";
import { useDashboardStats } from "@/composables/useDashboardStats";
import { useAuthStore } from "@/stores/auth";

const { t } = useI18n({ useScope: "global" });
// host and ocserv-wide figures are superadmin-only; staff see their own scope
const serverStats = Boolean(useAuthStore().user?.superadmin);
const {
  homeOverview,
  systemStats,
  containerStats,
  ocservStats,
  homeLoading,
  systemLoading,
  ocservLoading,
  homeError,
  systemError,
  containerError,
  ocservError,
} = useDashboardStats(serverStats);
</script>

<template>
  <DashboardLayout>
    <div class="flex flex-col gap-6">
      <h1 class="text-2xl font-semibold tracking-tight">
        {{ t("dashboard.title") }}
      </h1>
      <DashboardHomeOverview
        :overview="homeOverview"
        :loading="homeLoading"
        :error="homeError"
      />
      <SystemUsage
        v-if="serverStats"
        :stats="systemStats"
        :container-stats="containerStats"
        :loading="systemLoading"
        :error="systemError"
        :container-error="containerError"
      />
      <OcservStatistics
        v-if="serverStats"
        :stats="ocservStats"
        :loading="ocservLoading"
        :error="ocservError"
      />
      <DashboardHomeStatistics
        :overview="homeOverview"
        :loading="homeLoading"
      />
    </div>
  </DashboardLayout>
</template>
