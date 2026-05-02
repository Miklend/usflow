export type User = {
  id: string;
  telegram_id?: number;
  name: string;
};

export type AuthResponse = {
  user: User;
  token: string;
};

export type Room = {
  id: string;
  title: string;
  type: "pair" | "group";
  max_members: number;
};

export type RoomMember = {
  id: string;
  room_id: string;
  user_id: string;
  role: "owner" | "member";
  status: "active" | "invited" | "left";
  user_name: string;
};

export type TestMember = {
  id: string;
  room_id: string;
  name: string;
};

export type ActivityGroup = {
  id: string;
  title: string;
};

export type Activity = {
  id: string;
  title: string;
  description: string;
  activity_group_id?: string;
};

export type Voter = {
  actor_type: "user" | "test_member";
  user_id?: string;
  user_name?: string;
  test_member_id?: string;
  test_name?: string;
  value: "like" | "dislike";
};

export type RoomActivityItem = {
  activity: Activity;
  activity_group?: ActivityGroup;
  likes_count: number;
  dislikes_count: number;
  members_count: number;
  required_likes: number;
  is_matched: boolean;
  voters: Voter[];
  pending_voters: string[];
};

export type SwipeResult = {
  activity_id: string;
  room_id: string;
  likes_count: number;
  members_count: number;
  required_likes: number;
  is_matched: boolean;
  match_id?: string;
};

export type Match = {
  id: string;
  room_id: string;
  activity_id: string;
  likes_count: number;
  members_count: number;
  created_at: string;
};

