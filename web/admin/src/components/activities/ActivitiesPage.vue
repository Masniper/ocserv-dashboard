<script setup lang="ts">
import { FileClock, RefreshCw } from "@lucide/vue";
import { computed, onMounted, shallowRef } from "vue";
import { useI18n } from "vue-i18n";

import type { ModelsUsersLookup } from "@/api/generated";
import { normalizeApiError } from "@/api/http";
import {
  activityActionKey,
  getActivities,
  getStaffLookup,
  type Activity,
} from "@/api/services/activities";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Card, CardContent, CardFooter } from "@/components/ui/card";
import { Field, FieldLabel } from "@/components/ui/field";
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationNext,
  PaginationPrevious,
} from "@/components/ui/pagination";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableEmpty,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";

const { locale, t } = useI18n({ useScope: "global" });
const activities = shallowRef<Activity[]>([]);
const staffs = shallowRef<ModelsUsersLookup[]>([]);
const staff = shallowRef("all");
const loading = shallowRef(true);
const error = shallowRef("");
const page = shallowRef(1);
const size = shallowRef(25);
const total = shallowRef(0);
const totalPages = computed(() =>
  Math.max(1, Math.ceil(total.value / size.value)),
);

async function load(nextPage = page.value): Promise<void> {
  loading.value = true;
  error.value = "";
  try {
    const response = await getActivities(
      nextPage,
      size.value,
      staff.value === "all" ? undefined : Number(staff.value),
    );
    activities.value = response.result ?? [];
    page.value = response.meta.page;
    size.value = response.meta.size;
    total.value = response.meta.total_records;
  } catch (cause) {
    error.value = normalizeApiError(cause).message;
  } finally {
    loading.value = false;
  }
}

function actionLabel(activity: Activity): string {
  const key = activityActionKey(activity.method, activity.path);
  return key
    ? t(`activities.actions.${key}`)
    : `${activity.method} ${activity.path}`;
}

function formatDate(value: string): string {
  const date = new Date(value);
  return Number.isNaN(date.getTime())
    ? value
    : new Intl.DateTimeFormat(locale.value, {
        dateStyle: "medium",
        timeStyle: "medium",
      }).format(date);
}

onMounted(() => {
  void load();
  // The filter is optional, so a failed lookup only leaves it at "All staff".
  getStaffLookup()
    .then((result) => (staffs.value = result))
    .catch(() => undefined);
});
</script>

<template>
  <div class="flex flex-col gap-6">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">
        {{ t("activities.title") }}
      </h1>
      <p class="text-sm text-muted-foreground">
        {{ t("activities.description") }}
      </p>
    </div>
    <div class="flex flex-wrap items-end gap-4">
      <Field class="w-48"
        ><FieldLabel>{{ t("activities.staff") }}</FieldLabel
        ><Select
          v-model="staff"
          :disabled="loading"
          @update:model-value="load(1)"
          ><SelectTrigger><SelectValue /></SelectTrigger
          ><SelectContent
            ><SelectGroup
              ><SelectItem value="all">{{
                t("activities.allStaff")
              }}</SelectItem
              ><SelectItem
                v-for="item in staffs"
                :key="item.id"
                :value="String(item.id)"
                >{{ item.username }}</SelectItem
              ></SelectGroup
            ></SelectContent
          ></Select
        ></Field
      >
      <Field class="w-32"
        ><FieldLabel>{{ t("activities.pageSize") }}</FieldLabel
        ><Select
          v-model="size"
          :disabled="loading"
          @update:model-value="load(1)"
          ><SelectTrigger><SelectValue /></SelectTrigger
          ><SelectContent
            ><SelectGroup
              ><SelectItem :value="10">10</SelectItem
              ><SelectItem :value="25">25</SelectItem
              ><SelectItem :value="50">50</SelectItem
              ><SelectItem :value="100">100</SelectItem></SelectGroup
            ></SelectContent
          ></Select
        ></Field
      >
      <Button variant="outline" :disabled="loading" @click="load()"
        ><RefreshCw data-icon="inline-start" />{{
          t("activities.refresh")
        }}</Button
      >
    </div>
    <Alert v-if="error" variant="error"
      ><AlertTitle>{{ t("activities.requestFailed") }}</AlertTitle
      ><AlertDescription>{{ error }}</AlertDescription></Alert
    >
    <Card
      ><CardContent>
        <div
          v-if="loading && activities.length === 0"
          class="flex flex-col gap-3"
        >
          <Skeleton v-for="item in 6" :key="item" class="h-12 w-full" />
        </div>
        <Table v-else
          ><TableHeader
            ><TableRow
              ><TableHead>{{ t("activities.time") }}</TableHead
              ><TableHead>{{ t("activities.staff") }}</TableHead
              ><TableHead>{{ t("activities.action") }}</TableHead
              ><TableHead>{{ t("activities.target") }}</TableHead
              ><TableHead>{{ t("activities.status") }}</TableHead></TableRow
            ></TableHeader
          ><TableBody
            ><TableEmpty v-if="activities.length === 0" :colspan="5"
              ><div class="flex flex-col items-center gap-2 py-6">
                <FileClock /><span class="font-medium">{{
                  t("activities.noActivities")
                }}</span
                ><span class="text-sm text-muted-foreground">{{
                  t("activities.noActivitiesDescription")
                }}</span>
              </div></TableEmpty
            ><TableRow v-for="activity in activities" :key="activity.id"
              ><TableCell class="whitespace-nowrap">{{
                formatDate(activity.created_at)
              }}</TableCell
              ><TableCell class="font-medium">{{ activity.username }}</TableCell
              ><TableCell :title="`${activity.method} ${activity.path}`">{{
                actionLabel(activity)
              }}</TableCell
              ><TableCell class="max-w-48 truncate">{{
                activity.target || "—"
              }}</TableCell
              ><TableCell
                ><Badge
                  :variant="activity.status < 400 ? 'secondary' : 'destructive'"
                  >{{ activity.status }}</Badge
                ></TableCell
              ></TableRow
            ></TableBody
          ></Table
        > </CardContent
      ><CardFooter
        v-if="total > 0"
        class="grid items-center gap-3 sm:grid-cols-[1fr_auto_1fr]"
        ><span class="text-sm text-muted-foreground">{{
          t("activities.pageStatus", { page, pages: totalPages, total })
        }}</span
        ><Pagination
          v-slot="{ page: currentPage }"
          class="mx-auto w-auto"
          :disabled="loading"
          :items-per-page="size"
          :page="page"
          :sibling-count="1"
          show-edges
          :total="total"
          @update:page="load"
          ><PaginationContent v-slot="{ items }"
            ><PaginationPrevious :label="t('activities.previous')" /><template
              v-for="(item, index) in items"
              :key="`${item.type}-${index}`"
              ><PaginationItem
                v-if="item.type === 'page'"
                :value="item.value"
                :is-active="item.value === currentPage"
                >{{ item.value }}</PaginationItem
              ><PaginationEllipsis
                v-else
                :index="index"
                :label="t('activities.morePages')" /></template
            ><PaginationNext
              :label="
                t('activities.next')
              " /></PaginationContent></Pagination></CardFooter
    ></Card>
  </div>
</template>
