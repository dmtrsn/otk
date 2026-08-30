CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    login varchar(80) NOT NULL,
    email varchar(254) NOT NULL,
    password_hash text NOT NULL,
    role varchar(16) NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'editor', 'admin')),
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS users_login_lower_uidx ON users (lower(login));
CREATE UNIQUE INDEX IF NOT EXISTS users_email_lower_uidx ON users (lower(email));

CREATE TABLE IF NOT EXISTS sessions (
    token_hash bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    ip inet,
    user_agent varchar(512) NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS sessions_user_idx ON sessions (user_id);
CREATE INDEX IF NOT EXISTS sessions_expiry_idx ON sessions (expires_at);

CREATE TABLE IF NOT EXISTS pages (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug varchar(120) NOT NULL UNIQUE,
    title varchar(240) NOT NULL,
    lead text NOT NULL DEFAULT '',
    body_html text NOT NULL DEFAULT '',
    parent_slug varchar(120) NOT NULL DEFAULT '',
    in_menu boolean NOT NULL DEFAULT true,
    menu_order integer NOT NULL DEFAULT 100,
    published boolean NOT NULL DEFAULT true,
    meta_title varchar(240) NOT NULL DEFAULT '',
    meta_description varchar(320) NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS pages_menu_idx ON pages (parent_slug, menu_order) WHERE in_menu;

CREATE TABLE IF NOT EXISTS news_categories (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug varchar(100) NOT NULL UNIQUE,
    name varchar(160) NOT NULL
);

CREATE TABLE IF NOT EXISTS news (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id uuid REFERENCES news_categories(id) ON DELETE SET NULL,
    slug varchar(160) NOT NULL UNIQUE,
    title varchar(260) NOT NULL,
    excerpt text NOT NULL DEFAULT '',
    body_html text NOT NULL DEFAULT '',
    cover_url text NOT NULL DEFAULT '',
    published boolean NOT NULL DEFAULT false,
    published_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS news_published_idx ON news (published_at DESC) WHERE published;
CREATE INDEX IF NOT EXISTS news_category_idx ON news (category_id, published_at DESC);

CREATE TABLE IF NOT EXISTS faqs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    question text NOT NULL,
    answer text NOT NULL,
    sort_order integer NOT NULL DEFAULT 100,
    published boolean NOT NULL DEFAULT true
);

CREATE TABLE IF NOT EXISTS documents (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    title varchar(260) NOT NULL,
    description text NOT NULL DEFAULT '',
    file_url text NOT NULL,
    file_type varchar(40) NOT NULL DEFAULT '',
    file_size bigint NOT NULL DEFAULT 0,
    sort_order integer NOT NULL DEFAULT 100,
    published boolean NOT NULL DEFAULT true,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS offices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    city varchar(120) NOT NULL,
    name varchar(200) NOT NULL,
    address text NOT NULL,
    phone varchar(80) NOT NULL DEFAULT '',
    email varchar(254) NOT NULL DEFAULT '',
    working_time text NOT NULL DEFAULT '',
    latitude double precision NOT NULL DEFAULT 0,
    longitude double precision NOT NULL DEFAULT 0,
    sort_order integer NOT NULL DEFAULT 100
);

CREATE TABLE IF NOT EXISTS card_products (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    city varchar(120) NOT NULL,
    slug varchar(140) NOT NULL UNIQUE,
    name varchar(220) NOT NULL,
    audience varchar(160) NOT NULL DEFAULT '',
    description text NOT NULL DEFAULT '',
    accent varchar(20) NOT NULL DEFAULT 'blue',
    sort_order integer NOT NULL DEFAULT 100,
    published boolean NOT NULL DEFAULT true
);
CREATE INDEX IF NOT EXISTS card_products_city_idx ON card_products (city, sort_order);

CREATE TABLE IF NOT EXISTS tariffs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    city varchar(120) NOT NULL,
    name varchar(220) NOT NULL,
    description text NOT NULL DEFAULT '',
    price_kopeks bigint NOT NULL CHECK (price_kopeks >= 0),
    period varchar(120) NOT NULL DEFAULT '',
    sort_order integer NOT NULL DEFAULT 100,
    published boolean NOT NULL DEFAULT true
);

CREATE TABLE IF NOT EXISTS feedback (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name varchar(160) NOT NULL,
    email varchar(254) NOT NULL,
    phone varchar(80) NOT NULL DEFAULT '',
    topic varchar(200) NOT NULL,
    message text NOT NULL,
    status varchar(24) NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'in_progress', 'closed')),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS feedback_created_idx ON feedback (created_at DESC);

CREATE TABLE IF NOT EXISTS transport_cards (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    encrypted_number bytea NOT NULL,
    number_fingerprint bytea NOT NULL,
    masked_number varchar(80) NOT NULL,
    name varchar(120) NOT NULL DEFAULT 'Моя карта',
    city varchar(120) NOT NULL DEFAULT 'Самара',
    balance_kopeks bigint NOT NULL DEFAULT 0,
    last_synced_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);
CREATE INDEX IF NOT EXISTS transport_cards_user_idx ON transport_cards (user_id, created_at) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS transport_cards_user_fingerprint_uidx
    ON transport_cards (user_id, number_fingerprint)
    WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS payments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    card_id uuid NOT NULL REFERENCES transport_cards(id) ON DELETE RESTRICT,
    amount_kopeks bigint NOT NULL CHECK (amount_kopeks BETWEEN 100 AND 10000000),
    status varchar(24) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid', 'failed', 'cancelled')),
    provider varchar(40) NOT NULL DEFAULT '',
    provider_payment_id varchar(240) NOT NULL DEFAULT '',
    payment_url text NOT NULL DEFAULT '',
    failure_reason text NOT NULL DEFAULT '',
    paid_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS payments_user_idx ON payments (user_id, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS payments_provider_uidx
    ON payments (provider, provider_payment_id)
    WHERE provider_payment_id <> '';

CREATE TABLE IF NOT EXISTS audit_log (
    id bigserial PRIMARY KEY,
    actor_id uuid REFERENCES users(id) ON DELETE SET NULL,
    action varchar(120) NOT NULL,
    entity varchar(120) NOT NULL,
    entity_id varchar(160) NOT NULL DEFAULT '',
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
    ip inet,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS audit_created_idx ON audit_log (created_at DESC);
CREATE INDEX IF NOT EXISTS audit_actor_idx ON audit_log (actor_id, created_at DESC);

INSERT INTO news_categories (slug, name) VALUES
    ('company', 'Новости компании'),
    ('transport', 'Транспортные карты'),
    ('important', 'Важная информация')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO pages (slug, title, lead, body_html, parent_slug, in_menu, menu_order, published, meta_title, meta_description) VALUES
    ('home', 'Пассажирам', 'Удобная оплата проезда в Самаре и Самарской области', '<p>Транспортная карта объединяет оплату поездок, пополнение баланса и понятную историю операций в одном сервисе.</p>', '', true, 10, true, 'ОТК — транспортная карта Самарской области', 'Карты, тарифы, пополнение баланса и новости общественного транспорта Самарской области.'),
    ('about', 'О компании', 'Единый оператор безналичной оплаты проезда', '<h2>Объединённая транспортная карта</h2><p>ООО «ОТК» обслуживает систему бесконтактной оплаты проезда в общественном транспорте Самары и Самарской области. Система принимает общегражданские, социальные, школьные и студенческие карты, а также поддерживает современные цифровые способы оплаты.</p><p>Наша задача — сделать ежедневные поездки понятнее, быстрее и удобнее для каждого пассажира.</p>', '', true, 20, true, '', ''),
    ('cards', 'Виды карт', 'Подберите карту под свои поездки', '<p>Доступные виды транспортных карт зависят от муниципального образования и категории пассажира. Выберите город и подходящий вариант.</p>', '', true, 30, true, '', ''),
    ('bank-cards', 'Банковские карты', 'Оплачивайте проезд бесконтактной банковской картой', '<h2>Оплата банковской картой</h2><p>Для оплаты приложите бесконтактную карту к терминалу один раз и дождитесь подтверждения. Историю поездок можно проверить в личном кабинете пассажира НСПК.</p><p><a href="https://bilet.nspk.ru" target="_blank">Личный кабинет пассажира НСПК</a></p><p><a href="https://securepayments.sberbank.ru/sberbilet" target="_blank">СберБилет</a></p>', 'cards', false, 40, true, '', ''),
    ('tariffs', 'Тарифы', 'Актуальная стоимость проезда и проездных', '<p>Стоимость зависит от города, вида транспорта и выбранного проездного. Данные ниже можно обновлять из административной панели.</p>', '', true, 40, true, '', ''),
    ('payment-methods', 'Способы оплаты', 'Пополняйте карту удобным способом', '<h2>Онлайн</h2><p>В личном кабинете на сайте, через СберБанк Онлайн, ВТБ Онлайн, ГородПэй или мобильное приложение ОТК.</p><h2>Офлайн</h2><p>В терминалах на станциях метро, отделениях Почты России, СППК и офисах обслуживания ОТК.</p><h2>Отложенное пополнение</h2><p>После онлайн-платежа приложите карту к терминалу в транспорте или к телефону с NFC в приложении ОТК, чтобы записать пополнение.</p>', '', true, 50, true, '', ''),
    ('faq', 'Частые вопросы', 'Короткие ответы о картах, оплате и поездках', '', '', true, 60, true, '', ''),
    ('documents', 'Документы', 'Правила системы и документы компании', '<p>В разделе опубликованы правила пользования системой, основные положения и документы оператора.</p>', '', true, 70, true, '', ''),
    ('rules', 'Правила системы', 'Основные положения и приложения', '<h2>Правила использования транспортной карты</h2><p>Полная редакция правил и приложения публикуются оператором и доступны для скачивания в разделе документов.</p>', 'documents', false, 10, true, '', ''),
    ('privacy', 'Политика обработки персональных данных', 'Как ОТК обрабатывает и защищает данные пользователей сайта', '<h2>Общие положения</h2><p>ООО «Объединённая транспортная карта» обрабатывает персональные данные только для регистрации, предоставления функций личного кабинета, выполнения платежей и ответа на обращения.</p><h2>Какие данные используются</h2><p>Логин, электронная почта, сведения об обращениях и зашифрованные идентификаторы транспортных карт. Банковские реквизиты вводятся на стороне платёжного шлюза и сайтом ОТК не хранятся.</p><h2>Защита и сроки хранения</h2><p>Доступ разграничивается по ролям, соединение защищается TLS, а номера карт хранятся с шифрованием AES-256-GCM. Запрос об уточнении или удалении данных можно направить через форму обратной связи.</p>', 'documents', false, 20, true, '', ''),
    ('contacts', 'Контакты', 'Офисы обслуживания и горячая линия', '<p>Выберите ближайший офис или отправьте обращение через форму. Ответ придёт на указанную электронную почту.</p>', '', true, 80, true, '', ''),
    ('fiscalization', 'Получить чек', 'Фискализация по номеру билета или платежа', '<p>Введите один из идентификаторов с билета или операции пополнения. Сервис найдёт электронный чек, если данные уже переданы оператору фискальных данных.</p>', '', false, 90, true, '', '')
ON CONFLICT (slug) DO NOTHING;

INSERT INTO news (category_id, slug, title, excerpt, body_html, cover_url, published, published_at)
SELECT c.id, 'welcome-new-site', 'ОТК обновляет сервисы для пассажиров', 'Новый сайт объединяет информацию о картах, тарифах и онлайн-пополнении.', '<p>Мы обновляем цифровые сервисы ОТК, чтобы нужную информацию было проще найти с компьютера и телефона.</p><p>В личном кабинете можно привязать транспортную карту, посмотреть поездки и перейти к безопасному пополнению.</p>', '', true, now() - interval '2 days'
FROM news_categories c WHERE c.slug = 'company'
ON CONFLICT (slug) DO NOTHING;

INSERT INTO news (category_id, slug, title, excerpt, body_html, cover_url, published, published_at)
SELECT c.id, 'deferred-topup', 'Как записать отложенное пополнение', 'Используйте терминал в транспорте, приложение с NFC или обратитесь в офис ОТК.', '<p>Если отложенное пополнение не записалось на карту из-за отсутствия связи, приложите карту к телефону с NFC в приложении ОТК либо обратитесь в офис обслуживания.</p>', '', true, now() - interval '8 days'
FROM news_categories c WHERE c.slug = 'important'
ON CONFLICT (slug) DO NOTHING;

INSERT INTO news (category_id, slug, title, excerpt, body_html, cover_url, published, published_at)
SELECT c.id, 'contactless-payment', 'Оплата проезда без наличных', 'Транспортные и банковские карты помогают оплачивать поездку одним касанием.', '<p>Приложите карту к валидатору и дождитесь разрешающего сигнала. Повторно прикладывать карту для одной оплаты не нужно.</p>', '', true, now() - interval '15 days'
FROM news_categories c WHERE c.slug = 'transport'
ON CONFLICT (slug) DO NOTHING;

INSERT INTO faqs (question, answer, sort_order) VALUES
    ('Где проверить баланс транспортной карты?', 'Добавьте карту в личном кабинете. Текущий баланс появится рядом с номером карты после синхронизации с транспортной системой.', 10),
    ('Когда зачисляется онлайн-пополнение?', 'Платёж подтверждается сразу, затем пополнение нужно записать на карту через терминал в транспорте или телефон с NFC. Срок зависит от обмена данными с транспортной системой.', 20),
    ('Что делать, если карта не принимается?', 'Проверьте баланс и срок действия проездного. Если данные корректны, обратитесь на горячую линию или в офис ОТК, взяв карту с собой.', 30),
    ('Можно ли вернуть ошибочный платёж?', 'Отправьте обращение через форму обратной связи и укажите номер операции. Специалист проверит статус и сообщит доступный порядок возврата.', 40),
    ('Безопасно ли сохранять карту в кабинете?', 'Номер карты хранится в зашифрованном виде. В интерфейсе отображаются только последние четыре цифры.', 50)
ON CONFLICT DO NOTHING;

INSERT INTO documents (title, description, file_url, file_type, sort_order) VALUES
    ('Правила транспортной системы', 'Основные положения использования транспортных карт.', '/rules', 'HTML', 10),
    ('Политика обработки персональных данных', 'Условия обработки и защиты персональных данных пользователей.', '/privacy', 'HTML', 20)
ON CONFLICT DO NOTHING;

INSERT INTO offices (city, name, address, phone, email, working_time, latitude, longitude, sort_order) VALUES
    ('Самара', 'Главный офис', 'ул. Крупской, д. 1, офис 9', '+7 (846) 207-31-68', 'info@s-otk.ru', 'Пн–Пт 09:00–18:00, перерыв 13:00–14:00', 53.1851, 50.0867, 10),
    ('Самара', 'Офис на Мориса Тореза', 'ул. Мориса Тореза, д. 67А', '+7 (846) 260-28-23', 'info@s-otk.ru', 'Пн–Пт 09:00–18:00, Сб 10:00–14:00', 53.1915, 50.1872, 20),
    ('Новокуйбышевск', 'Офис обслуживания', 'ул. Молодёжная, д. 1, офис 221', '+7 (84635) 5-05-90', 'info@s-otk.ru', 'Пн–Пт 09:00–15:00, перерыв 12:00–12:30', 53.0995, 49.9478, 30),
    ('Тольятти', 'Офис обслуживания', 'ул. Гагарина, д. 6, офис 211', '+7 (8482) 24-92-52', 'info@s-otk.ru', 'Пн–Пт 09:00–18:00, перерыв 13:00–14:00', 53.5078, 49.4204, 40)
ON CONFLICT DO NOTHING;

INSERT INTO card_products (city, slug, name, audience, description, accent, sort_order) VALUES
    ('Самара', 'samara-civil', 'Общегражданская карта', 'Для регулярных поездок', 'Электронный кошелёк и доступные городские проездные.', 'blue', 10),
    ('Самара', 'samara-social', 'Социальная карта', 'Для льготных категорий', 'Льготные тарифы при наличии подтверждённого права.', 'green', 20),
    ('Самара', 'samara-student', 'Студенческая карта', 'Для студентов очной формы', 'Льготный проезд в период обучения.', 'violet', 30),
    ('Самара', 'samara-school', 'Карта школьника', 'Для учащихся школ', 'Льготные поездки и удобное пополнение.', 'orange', 40),
    ('Тольятти', 'tolyatti-civil', 'Транспортная карта Тольятти', 'Для жителей и гостей города', 'Оплата поездок в городском общественном транспорте.', 'blue', 50),
    ('Сызрань', 'syzran-civil', 'Транспортная карта Сызрани', 'Для жителей и гостей города', 'Безналичная оплата проезда и контроль баланса.', 'green', 60),
    ('Новокуйбышевск', 'novokuybyshevsk-civil', 'Карта Новокуйбышевска', 'Для регулярных поездок', 'Единый удобный способ оплаты городского транспорта.', 'violet', 70),
    ('Жигулёвск', 'zhigulevsk-civil', 'Карта Жигулёвска', 'Для регулярных поездок', 'Пополнение баланса и оплата проезда без наличных.', 'orange', 80),
    ('Кинель', 'kinel-civil', 'Карта Кинеля', 'Для регулярных поездок', 'Транспортная карта для городских маршрутов.', 'blue', 90)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO tariffs (city, name, description, price_kopeks, period, sort_order) VALUES
    ('Самара', 'Электронный кошелёк', 'Разовая поездка с оплатой транспортной картой.', 4000, 'за поездку', 10),
    ('Самара', 'Безлимитный городской', 'Неограниченное число поездок на муниципальном транспорте.', 225000, '30 дней', 20),
    ('Самара', 'Студенческий', 'Льготный проездной для студентов очной формы.', 102000, '30 дней', 30),
    ('Самара', 'Школьный', 'Льготный проездной для учащихся.', 90000, '30 дней', 40),
    ('Тольятти', 'Электронный кошелёк', 'Разовая поездка с транспортной картой.', 3800, 'за поездку', 50)
ON CONFLICT DO NOTHING;
