CREATE TABLE IF NOT EXISTS rooms (
    id UUID PRIMARY KEY,
    -- Я всё понимаю, век цифровизации, но где ты видел переговорки с uuid? Может просто номер?
    -- Тем более их по условию 50 штук всего...
    name TEXT NOT NULL,
    description TEXT,
    capacity INTEGER, -- SMALLINT врядли в переговорке будет > 255 человек?
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS schedules (
    id UUID PRIMARY KEY,
    room_id UUID NOT NULL REFERENCES rooms(id),
    days_of_week INTEGER[] NOT NULL,
    start_time TIME NOT NULL,
    end_time TIME NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Не совсем понял логику, время у нас само по себе "уникальное"
-- Можно обойтись без id и использовать start_time как PK
CREATE TABLE IF NOT EXISTS slots (
    id UUID PRIMARY KEY,
    room_id UUID NOT NULL REFERENCES rooms(id),
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Индекс это правильно, но на время
-- Смысл поддерживать б-дерево на рандомном числе?
-- Если уже очень хочется uuid, то можно было взять 7ю версию, она нативно поддерживает время
-- Ты знаешь, как работает index в psql, кстати?
CREATE INDEX IF NOT EXISTS idx_slots_room_start ON slots(room_id, start_time);

CREATE TABLE IF NOT EXISTS bookings (
    id UUID PRIMARY KEY,
    slot_id UUID NOT NULL REFERENCES slots(id),
    user_id UUID NOT NULL,
    -- ну вот опять, у нас по условию 10к пользователей,
    -- UUIDv4 поддерживает до 2^122 комбинаций, и зачем такой оверхед...
    status TEXT NOT NULL CHECK (status IN ('active', 'cancelled')),
    conference_link TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- аналогично
CREATE INDEX IF NOT EXISTS idx_bookings_user ON bookings(user_id);

-- p.s. Увидел, что uuid это обязательно требование к слотам и пользователям, эни вей, может прочитав узнаешь что полезное
-- и всё равно лучше использовать UUIDv7 для временных меток и НЕ использовать его для переговорок
