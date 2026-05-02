CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE users (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  telegram_id BIGINT UNIQUE NULL,
  name TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  updated_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE TRIGGER trg_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE rooms (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  title TEXT NOT NULL,
  type TEXT NOT NULL CHECK (type IN ('pair','group')),
  created_by UUID REFERENCES users(id),
  max_members INT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  updated_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX idx_rooms_created_by ON rooms(created_by);

CREATE TRIGGER trg_rooms_updated_at
BEFORE UPDATE ON rooms
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE room_members (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role TEXT NOT NULL CHECK (role IN ('owner','member')),
  status TEXT NOT NULL CHECK (status IN ('active','invited','left')),
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  UNIQUE (room_id, user_id)
);

CREATE INDEX idx_room_members_room_id ON room_members(room_id);
CREATE INDEX idx_room_members_user_id ON room_members(user_id);

CREATE TABLE test_members (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  created_by UUID REFERENCES users(id),
  created_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX idx_test_members_room_id ON test_members(room_id);

CREATE TABLE activity_groups (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  updated_at TIMESTAMP NOT NULL DEFAULT now(),
  UNIQUE (user_id, title)
);

CREATE INDEX idx_activity_groups_user_id ON activity_groups(user_id);

CREATE TRIGGER trg_activity_groups_updated_at
BEFORE UPDATE ON activity_groups
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE activities (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  created_by UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  activity_group_id UUID NULL REFERENCES activity_groups(id),
  title TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  updated_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE INDEX idx_activities_created_by ON activities(created_by);
CREATE INDEX idx_activities_activity_group_id ON activities(activity_group_id);

CREATE TRIGGER trg_activities_updated_at
BEFORE UPDATE ON activities
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE activity_room_visibility (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  activity_id UUID NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  is_visible BOOLEAN NOT NULL DEFAULT true,
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  UNIQUE (activity_id, room_id)
);

CREATE INDEX idx_activity_room_visibility_room_id ON activity_room_visibility(room_id);
CREATE INDEX idx_activity_room_visibility_activity_id ON activity_room_visibility(activity_id);

CREATE TABLE swipes (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  activity_id UUID NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
  actor_type TEXT NOT NULL CHECK (actor_type IN ('user','test_member')),
  user_id UUID NULL REFERENCES users(id) ON DELETE CASCADE,
  test_member_id UUID NULL REFERENCES test_members(id) ON DELETE CASCADE,
  value TEXT NOT NULL CHECK (value IN ('like','dislike')),
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  updated_at TIMESTAMP NOT NULL DEFAULT now(),
  CONSTRAINT chk_swipes_actor_user CHECK (
    (actor_type = 'user' AND user_id IS NOT NULL AND test_member_id IS NULL) OR
    (actor_type = 'test_member' AND test_member_id IS NOT NULL AND user_id IS NULL)
  )
);

CREATE INDEX idx_swipes_room_id ON swipes(room_id);
CREATE INDEX idx_swipes_activity_id ON swipes(activity_id);

CREATE UNIQUE INDEX ux_swipes_room_activity_user
ON swipes(room_id, activity_id, user_id)
WHERE user_id IS NOT NULL;

CREATE UNIQUE INDEX ux_swipes_room_activity_test_member
ON swipes(room_id, activity_id, test_member_id)
WHERE test_member_id IS NOT NULL;

CREATE TRIGGER trg_swipes_updated_at
BEFORE UPDATE ON swipes
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE matches (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  activity_id UUID NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
  matched_by_rule TEXT NOT NULL DEFAULT 'majority',
  likes_count INT NOT NULL,
  members_count INT NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  UNIQUE (room_id, activity_id)
);

CREATE INDEX idx_matches_room_id ON matches(room_id);

