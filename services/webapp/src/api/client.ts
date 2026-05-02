import type {
  Activity,
  ActivityGroup,
  AuthResponse,
  Match,
  Room,
  RoomActivityItem,
  RoomMember,
  SwipeResult,
  TestMember
} from "../types";

type ApiError = { error: { code: string; message: string } };

export class ApiClient {
  constructor(private baseUrl: string) {}

  private async request<T>(path: string, init: RequestInit = {}, token?: string): Promise<T> {
    const headers: Record<string, string> = {
      ...(init.headers as any),
      "Content-Type": "application/json"
    };
    if (token) headers.Authorization = `Bearer ${token}`;

    const res = await fetch(`${this.baseUrl}${path}`, { ...init, headers });
    const text = await res.text();
    const json = text ? JSON.parse(text) : null;
    if (!res.ok) {
      const e = json as ApiError;
      throw new Error(e?.error?.message || `HTTP ${res.status}`);
    }
    return json as T;
  }

  health() {
    return fetch(`${this.baseUrl}/health`).then((r) => r.text());
  }

  authTelegram(telegram_id: number, name: string) {
    return this.request<AuthResponse>("/auth/telegram", { method: "POST", body: JSON.stringify({ telegram_id, name }) });
  }

  authTelegramWebApp(init_data: string) {
    return this.request<AuthResponse>("/auth/telegram-webapp", { method: "POST", body: JSON.stringify({ init_data }) });
  }

  listRooms(token: string) {
    return this.request<Room[]>("/rooms", { method: "GET" }, token);
  }

  createRoom(token: string, title: string, type: "pair" | "group") {
    return this.request<Room>("/rooms", { method: "POST", body: JSON.stringify({ title, type }) }, token);
  }

  getRoom(token: string, roomId: string) {
    return this.request<Room>(`/rooms/${roomId}`, { method: "GET" }, token);
  }

  listRoomMembers(token: string, roomId: string) {
    return this.request<RoomMember[]>(`/rooms/${roomId}/members`, { method: "GET" }, token);
  }

  listTestMembers(token: string, roomId: string) {
    return this.request<TestMember[]>(`/rooms/${roomId}/test-members`, { method: "GET" }, token);
  }

  createTestMember(token: string, roomId: string, name: string) {
    return this.request<TestMember>(`/rooms/${roomId}/test-members`, { method: "POST", body: JSON.stringify({ name }) }, token);
  }

  deleteTestMember(token: string, testMemberId: string) {
    return this.request<{ status: string }>(`/test-members/${testMemberId}`, { method: "DELETE" }, token);
  }

  listActivityGroups(token: string) {
    return this.request<ActivityGroup[]>("/activity-groups", { method: "GET" }, token);
  }

  createActivityGroup(token: string, title: string) {
    return this.request<ActivityGroup>("/activity-groups", { method: "POST", body: JSON.stringify({ title }) }, token);
  }

  updateActivityGroup(token: string, id: string, title: string) {
    return this.request<ActivityGroup>(`/activity-groups/${id}`, { method: "PATCH", body: JSON.stringify({ title }) }, token);
  }

  deleteActivityGroup(token: string, id: string) {
    return this.request<{ status: string }>(`/activity-groups/${id}`, { method: "DELETE" }, token);
  }

  createActivity(token: string, payload: { activity_group_id?: string; title: string; description: string; room_ids: string[] }) {
    return this.request<Activity>("/activities", { method: "POST", body: JSON.stringify(payload) }, token);
  }

  listRoomActivities(token: string, roomId: string) {
    return this.request<RoomActivityItem[]>(`/rooms/${roomId}/activities`, { method: "GET" }, token);
  }

  swipe(
    token: string,
    roomId: string,
    activityId: string,
    payload: { actor_type: "user" | "test_member"; value: "like" | "dislike"; test_member_id?: string }
  ) {
    return this.request<SwipeResult>(`/rooms/${roomId}/activities/${activityId}/swipes`, { method: "POST", body: JSON.stringify(payload) }, token);
  }

  listMatches(token: string, roomId: string) {
    return this.request<Match[]>(`/rooms/${roomId}/matches`, { method: "GET" }, token);
  }
}

