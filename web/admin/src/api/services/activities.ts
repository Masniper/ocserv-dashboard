import { requireAuthorizationHeader } from "@/api/auth-token";
import { api } from "@/api/client";
import { isTestMode } from "@/api/environment";
import type {
  ModelsActivity,
  ModelsUsersLookup,
  RequestMeta,
} from "@/api/generated";
import { httpClient } from "@/api/http";

export type Activity = ModelsActivity;
export type ActivitiesList = { meta: RequestMeta; result: Activity[] };

// Not in the generated client yet: GET /system/activities (fork addition).
export async function getActivities(
  page = 1,
  size = 25,
  userId?: number,
): Promise<ActivitiesList> {
  if (isTestMode) return { meta: { page, size, total_records: 0 }, result: [] };
  const response = await httpClient.get<ActivitiesList>("/system/activities", {
    params: { page, size, user_id: userId },
  });
  return response.data;
}

export async function getStaffLookup(): Promise<ModelsUsersLookup[]> {
  if (isTestMode) return [];
  const response = await api.systemUsers.systemUsersLookupGet({
    authorization: requireAuthorizationHeader(),
  });
  return response.data;
}

// Recorded paths are echo route patterns, so method + pattern names the action exactly.
const actionKeys: Record<string, string> = {
  "POST /ocserv/users": "createdUser",
  "PATCH /ocserv/users/:id": "updatedUser",
  "DELETE /ocserv/users/:id": "deletedUser",
  "PATCH /ocserv/users/bulk": "bulkUpdatedUsers",
  "DELETE /ocserv/users/bulk": "bulkDeletedUsers",
  "PATCH /ocserv/users/bulk/status": "bulkChangedStatus",
  "PATCH /ocserv/users/bulk/group": "changedGroup",
  "POST /ocserv/users/:username/disconnect": "disconnectedUser",
  "POST /ocserv/users/:id/disconnect_by_id": "disconnectedSession",
  "POST /ocserv/users/:username/terminate": "terminatedUser",
  "POST /ocserv/users/:id/terminate_by_id": "terminatedSession",
  "POST /ocserv/users/:id/lock": "lockedUser",
  "POST /ocserv/users/:id/unlock": "unlockedUser",
  "POST /ocserv/users/:id/reset-usage": "resetUsage",
  "POST /ocserv/users/:id/activate": "activatedUser",
  "POST /ocserv/users/:id/certificate": "createdCertificate",
  "POST /ocserv/groups": "createdGroup",
  "PATCH /ocserv/groups/:id": "updatedGroup",
  "DELETE /ocserv/groups/:id": "deletedGroup",
  "POST /auth/logout": "loggedOut",
  "DELETE /auth/sessions/:id": "revokedSession",
  "POST /system/users/password": "changedOwnPassword",
  "PATCH /system": "updatedSettings",
  "POST /system/users": "createdStaff",
  "POST /system/users/:id/password": "changedStaffPassword",
  "PATCH /system/users/:id/allowed-group": "changedStaffGroup",
  "DELETE /system/users/:id": "deletedStaff",
};

/** i18n key under `activities.actions`, or undefined when the raw METHOD path should be shown. */
export function activityActionKey(
  method: string,
  path: string,
): string | undefined {
  return actionKeys[`${method} ${path.replace(/^\/api(?=\/)/, "")}`];
}
