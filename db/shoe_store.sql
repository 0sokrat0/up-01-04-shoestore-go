IF DB_ID('ShoeStore') IS NULL CREATE DATABASE ShoeStore COLLATE Cyrillic_General_CI_AS;
GO
USE ShoeStore;
GO

CREATE TABLE role (
  role_id int IDENTITY(1, 1),
  title   nvarchar(100) NOT NULL,
  CONSTRAINT pk_role PRIMARY KEY (role_id),
  CONSTRAINT uq_role_title UNIQUE (title)
);

CREATE TABLE app_user (
  user_id     int IDENTITY(1, 1),
  role_id     int NOT NULL,
  surname     nvarchar(100) NOT NULL,
  first_name  nvarchar(100) NOT NULL,
  patronymic  nvarchar(100),
  login       nvarchar(100) NOT NULL,
  password    nvarchar(100) NOT NULL,
  CONSTRAINT pk_app_user PRIMARY KEY (user_id),
  CONSTRAINT uq_app_user_login UNIQUE (login),
  CONSTRAINT fk_app_user_role_id FOREIGN KEY (role_id) REFERENCES role (role_id)
);

CREATE TABLE unit (
  unit_id int IDENTITY(1, 1),
  title   nvarchar(50) NOT NULL,
  CONSTRAINT pk_unit PRIMARY KEY (unit_id),
  CONSTRAINT uq_unit_title UNIQUE (title)
);

CREATE TABLE supplier (
  supplier_id int IDENTITY(1, 1),
  title       nvarchar(100) NOT NULL,
  CONSTRAINT pk_supplier PRIMARY KEY (supplier_id),
  CONSTRAINT uq_supplier_title UNIQUE (title)
);

CREATE TABLE manufacturer (
  manufacturer_id int IDENTITY(1, 1),
  title           nvarchar(100) NOT NULL,
  CONSTRAINT pk_manufacturer PRIMARY KEY (manufacturer_id),
  CONSTRAINT uq_manufacturer_title UNIQUE (title)
);

CREATE TABLE category (
  category_id int IDENTITY(1, 1),
  title       nvarchar(100) NOT NULL,
  size_from   smallint NOT NULL,
  size_to     smallint NOT NULL,
  CONSTRAINT pk_category PRIMARY KEY (category_id),
  CONSTRAINT uq_category_title UNIQUE (title),
  CONSTRAINT ck_category_size_range CHECK (size_from > 0 AND size_from <= size_to)
);

CREATE TABLE product (
  article         nvarchar(20),
  title           nvarchar(100) NOT NULL,
  unit_id         int NOT NULL,
  price           decimal(10, 2) NOT NULL,
  supplier_id     int NOT NULL,
  manufacturer_id int NOT NULL,
  category_id     int NOT NULL,
  discount        smallint NOT NULL CONSTRAINT df_product_discount DEFAULT 0,
  description     nvarchar(max),
  photo           nvarchar(100),
  CONSTRAINT pk_product PRIMARY KEY (article),
  CONSTRAINT ck_product_price CHECK (price > 0),
  CONSTRAINT ck_product_discount CHECK (discount BETWEEN 0 AND 100),
  CONSTRAINT fk_product_unit_id FOREIGN KEY (unit_id) REFERENCES unit (unit_id),
  CONSTRAINT fk_product_supplier_id FOREIGN KEY (supplier_id) REFERENCES supplier (supplier_id),
  CONSTRAINT fk_product_manufacturer_id FOREIGN KEY (manufacturer_id) REFERENCES manufacturer (manufacturer_id),
  CONSTRAINT fk_product_category_id FOREIGN KEY (category_id) REFERENCES category (category_id)
);

CREATE TABLE product_size (
  article  nvarchar(20),
  size     smallint,
  quantity int NOT NULL,
  CONSTRAINT pk_product_size PRIMARY KEY (article, size),
  CONSTRAINT ck_product_size_size CHECK (size > 0),
  CONSTRAINT ck_product_size_quantity CHECK (quantity >= 0),
  CONSTRAINT fk_product_size_article FOREIGN KEY (article) REFERENCES product (article) ON DELETE CASCADE
);

CREATE TABLE pickup_point (
  pickup_point_id int IDENTITY(1, 1),
  postal_code     nchar(6) NOT NULL,
  city            nvarchar(100) NOT NULL,
  street          nvarchar(100) NOT NULL,
  house           nvarchar(20),
  CONSTRAINT pk_pickup_point PRIMARY KEY (pickup_point_id),
  CONSTRAINT uq_pickup_point_address UNIQUE (postal_code, street, house)
);

CREATE TABLE order_status (
  order_status_id int IDENTITY(1, 1),
  title           nvarchar(50) NOT NULL,
  CONSTRAINT pk_order_status PRIMARY KEY (order_status_id),
  CONSTRAINT uq_order_status_title UNIQUE (title)
);

CREATE TABLE customer_order (
  order_id        int IDENTITY(1, 1),
  ordered_on      date NOT NULL,
  deliver_on      date NOT NULL,
  pickup_point_id int NOT NULL,
  user_id         int NOT NULL,
  pickup_code     int NOT NULL,
  order_status_id int NOT NULL,
  CONSTRAINT pk_customer_order PRIMARY KEY (order_id),
  CONSTRAINT ck_customer_order_dates CHECK (deliver_on >= ordered_on),
  CONSTRAINT fk_customer_order_pickup_point_id FOREIGN KEY (pickup_point_id) REFERENCES pickup_point (pickup_point_id),
  CONSTRAINT fk_customer_order_user_id FOREIGN KEY (user_id) REFERENCES app_user (user_id),
  CONSTRAINT fk_customer_order_order_status_id FOREIGN KEY (order_status_id) REFERENCES order_status (order_status_id)
);

CREATE TABLE order_item (
  order_id int,
  article  nvarchar(20),
  quantity int NOT NULL,
  CONSTRAINT pk_order_item PRIMARY KEY (order_id, article),
  CONSTRAINT ck_order_item_quantity CHECK (quantity > 0),
  CONSTRAINT fk_order_item_order_id FOREIGN KEY (order_id) REFERENCES customer_order (order_id) ON DELETE CASCADE,
  CONSTRAINT fk_order_item_article FOREIGN KEY (article) REFERENCES product (article)
);

GO

SET IDENTITY_INSERT role ON;
INSERT INTO role (role_id, title) VALUES (N'1', N'Авторизированный клиент');
INSERT INTO role (role_id, title) VALUES (N'2', N'Администратор');
INSERT INTO role (role_id, title) VALUES (N'3', N'Менеджер');
SET IDENTITY_INSERT role OFF;

SET IDENTITY_INSERT app_user ON;
INSERT INTO app_user (user_id, role_id, surname, first_name, patronymic, login, password) VALUES (N'1', N'2', N'Никифорова', N'Весения', N'Николаевна', N'94d5ous@gmail.com', N'uzWC67');
INSERT INTO app_user (user_id, role_id, surname, first_name, patronymic, login, password) VALUES (N'2', N'2', N'Сазонов', N'Руслан', N'Германович', N'uth4iz@mail.com', N'2L6KZG');
INSERT INTO app_user (user_id, role_id, surname, first_name, patronymic, login, password) VALUES (N'3', N'2', N'Одинцов', N'Серафим', N'Артёмович', N'yzls62@outlook.com', N'JlFRCZ');
INSERT INTO app_user (user_id, role_id, surname, first_name, patronymic, login, password) VALUES (N'4', N'3', N'Степанов', N'Михаил', N'Артёмович', N'1diph5e@tutanota.com', N'8ntwUp');
INSERT INTO app_user (user_id, role_id, surname, first_name, patronymic, login, password) VALUES (N'5', N'3', N'Ворсин', N'Петр', N'Евгеньевич', N'tjde7c@yahoo.com', N'YOyhfR');
INSERT INTO app_user (user_id, role_id, surname, first_name, patronymic, login, password) VALUES (N'6', N'3', N'Старикова', N'Елена', N'Павловна', N'wpmrc3do@tutanota.com', N'RSbvHv');
INSERT INTO app_user (user_id, role_id, surname, first_name, patronymic, login, password) VALUES (N'7', N'1', N'Михайлюк', N'Анна', N'Вячеславовна', N'5d4zbu@tutanota.com', N'rwVDh9');
INSERT INTO app_user (user_id, role_id, surname, first_name, patronymic, login, password) VALUES (N'8', N'1', N'Ситдикова', N'Елена', N'Анатольевна', N'ptec8ym@yahoo.com', N'LdNyos');
INSERT INTO app_user (user_id, role_id, surname, first_name, patronymic, login, password) VALUES (N'9', N'1', N'Ворсин', N'Петр', N'Евгеньевич', N'1qz4kw@mail.com', N'gynQMT');
INSERT INTO app_user (user_id, role_id, surname, first_name, patronymic, login, password) VALUES (N'10', N'1', N'Старикова', N'Елена', N'Павловна', N'4np6se@mail.com', N'AtnDjr');
SET IDENTITY_INSERT app_user OFF;

SET IDENTITY_INSERT unit ON;
INSERT INTO unit (unit_id, title) VALUES (N'1', N'шт.');
SET IDENTITY_INSERT unit OFF;

SET IDENTITY_INSERT supplier ON;
INSERT INTO supplier (supplier_id, title) VALUES (N'1', N'Kari');
INSERT INTO supplier (supplier_id, title) VALUES (N'2', N'Обувь для вас');
SET IDENTITY_INSERT supplier OFF;

SET IDENTITY_INSERT manufacturer ON;
INSERT INTO manufacturer (manufacturer_id, title) VALUES (N'1', N'Alessio Nesca');
INSERT INTO manufacturer (manufacturer_id, title) VALUES (N'2', N'CROSBY');
INSERT INTO manufacturer (manufacturer_id, title) VALUES (N'3', N'Kari');
INSERT INTO manufacturer (manufacturer_id, title) VALUES (N'4', N'Marco Tozzi');
INSERT INTO manufacturer (manufacturer_id, title) VALUES (N'5', N'Rieker');
INSERT INTO manufacturer (manufacturer_id, title) VALUES (N'6', N'Рос');
SET IDENTITY_INSERT manufacturer OFF;

SET IDENTITY_INSERT category ON;
INSERT INTO category (category_id, title, size_from, size_to) VALUES (N'1', N'Женская обувь', N'36', N'41');
INSERT INTO category (category_id, title, size_from, size_to) VALUES (N'2', N'Мужская обувь', N'40', N'45');
SET IDENTITY_INSERT category OFF;

INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'А112Т4', N'Ботинки', N'1', N'4990', N'1', N'3', N'1', N'3', N'Женские Ботинки демисезонные kari', N'1.png');
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'F635R4', N'Ботинки', N'1', N'3244', N'2', N'4', N'1', N'2', N'Ботинки Marco Tozzi женские демисезонные, размер 39, цвет бежевый', N'2.png');
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'H782T5', N'Туфли', N'1', N'4499', N'1', N'3', N'2', N'4', N'Туфли kari мужские классика MYZ21AW-450A, размер 43, цвет: черный', N'3.png');
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'G783F5', N'Ботинки', N'1', N'5900', N'1', N'6', N'2', N'2', N'Мужские ботинки Рос-Обувь кожаные с натуральным мехом', N'4.png');
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'J384T6', N'Ботинки', N'1', N'3800', N'2', N'5', N'2', N'2', N'B3430/14 Полуботинки мужские Rieker', N'5.png');
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'D572U8', N'Кроссовки', N'1', N'4100', N'2', N'6', N'2', N'3', N'129615-4 Кроссовки мужские', N'6.png');
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'F572H7', N'Туфли', N'1', N'2700', N'1', N'4', N'1', N'2', N'Туфли Marco Tozzi женские летние, размер 39, цвет черный', N'7.png');
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'D329H3', N'Полуботинки', N'1', N'1890', N'2', N'1', N'1', N'4', N'Полуботинки Alessio Nesca женские 3-30797-47, размер 37, цвет: бордовый', N'8.png');
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'B320R5', N'Туфли', N'1', N'4300', N'1', N'5', N'1', N'2', N'Туфли Rieker женские демисезонные, размер 41, цвет коричневый', N'9.jpg');
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'G432E4', N'Туфли', N'1', N'2800', N'1', N'3', N'1', N'3', N'Туфли kari женские TR-YR-413017, размер 37, цвет: черный', N'10.jpg');
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'S213E3', N'Полуботинки', N'1', N'2156', N'2', N'2', N'2', N'3', N'407700/01-01 Полуботинки мужские CROSBY', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'E482R4', N'Полуботинки', N'1', N'1800', N'1', N'3', N'1', N'2', N'Полуботинки kari женские MYZ20S-149, размер 41, цвет: черный', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'S634B5', N'Кеды', N'1', N'5500', N'2', N'2', N'2', N'3', N'Кеды Caprice мужские демисезонные, размер 42, цвет черный', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'K345R4', N'Полуботинки', N'1', N'2100', N'2', N'2', N'2', N'2', N'407700/01-02 Полуботинки мужские CROSBY', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'O754F4', N'Туфли', N'1', N'5400', N'2', N'5', N'1', N'4', N'Туфли женские демисезонные Rieker артикул 55073-68/37', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'G531F4', N'Ботинки', N'1', N'6600', N'1', N'3', N'1', N'12', N'Ботинки женские зимние ROMER арт. 893167-01 Черный', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'J542F5', N'Тапочки', N'1', N'500', N'1', N'3', N'2', N'13', N'Тапочки мужские Арт.70701-55-67син р.41', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'B431R5', N'Ботинки', N'1', N'2700', N'2', N'5', N'2', N'2', N'Мужские кожаные ботинки/мужские ботинки', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'P764G4', N'Туфли', N'1', N'6800', N'1', N'2', N'1', N'15', N'Туфли женские, ARGO, размер 38', N'11.png');
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'C436G5', N'Ботинки', N'1', N'10200', N'1', N'1', N'1', N'15', N'Ботинки женские, ARGO, размер 40', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'F427R5', N'Ботинки', N'1', N'11800', N'2', N'5', N'1', N'15', N'Ботинки на молнии с декоративной пряжкой FRAU', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'N457T5', N'Полуботинки', N'1', N'4600', N'1', N'2', N'1', N'3', N'Полуботинки Ботинки черные зимние, мех', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'D364R4', N'Туфли', N'1', N'12400', N'1', N'3', N'1', N'16', N'Туфли Luiza Belly женские Kate-lazo черные из натуральной замши', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'S326R5', N'Тапочки', N'1', N'9900', N'2', N'2', N'2', N'17', N'Мужские кожаные тапочки "Профиль С.Дали"', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'L754R4', N'Полуботинки', N'1', N'1700', N'1', N'3', N'1', N'2', N'Полуботинки kari женские WB2020SS-26, размер 38, цвет: черный', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'M542T5', N'Кроссовки', N'1', N'2800', N'2', N'5', N'2', N'18', N'Кроссовки мужские TOFA', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'D268G5', N'Туфли', N'1', N'4399', N'2', N'5', N'1', N'3', N'Туфли Rieker женские демисезонные, размер 36, цвет коричневый', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'T324F5', N'Сапоги', N'1', N'4699', N'1', N'2', N'1', N'2', N'Сапоги замша Цвет: синий', N'12.png');
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'K358H6', N'Тапочки', N'1', N'599', N'1', N'5', N'2', N'20', N'Тапочки мужские син р.41', NULL);
INSERT INTO product (article, title, unit_id, price, supplier_id, manufacturer_id, category_id, discount, description, photo) VALUES (N'H535R5', N'Ботинки', N'1', N'2300', N'2', N'5', N'1', N'2', N'Женские Ботинки демисезонные', NULL);

INSERT INTO product_size (article, size, quantity) VALUES (N'А112Т4', N'37', N'2');
INSERT INTO product_size (article, size, quantity) VALUES (N'А112Т4', N'38', N'4');
INSERT INTO product_size (article, size, quantity) VALUES (N'F635R4', N'38', N'5');
INSERT INTO product_size (article, size, quantity) VALUES (N'F635R4', N'39', N'8');
INSERT INTO product_size (article, size, quantity) VALUES (N'H782T5', N'42', N'2');
INSERT INTO product_size (article, size, quantity) VALUES (N'H782T5', N'43', N'3');
INSERT INTO product_size (article, size, quantity) VALUES (N'G783F5', N'41', N'3');
INSERT INTO product_size (article, size, quantity) VALUES (N'G783F5', N'42', N'5');
INSERT INTO product_size (article, size, quantity) VALUES (N'J384T6', N'42', N'6');
INSERT INTO product_size (article, size, quantity) VALUES (N'J384T6', N'43', N'10');
INSERT INTO product_size (article, size, quantity) VALUES (N'D572U8', N'41', N'2');
INSERT INTO product_size (article, size, quantity) VALUES (N'D572U8', N'44', N'4');
INSERT INTO product_size (article, size, quantity) VALUES (N'F572H7', N'38', N'6');
INSERT INTO product_size (article, size, quantity) VALUES (N'F572H7', N'39', N'8');
INSERT INTO product_size (article, size, quantity) VALUES (N'D329H3', N'37', N'4');
INSERT INTO product_size (article, size, quantity) VALUES (N'B320R5', N'40', N'2');
INSERT INTO product_size (article, size, quantity) VALUES (N'B320R5', N'41', N'4');
INSERT INTO product_size (article, size, quantity) VALUES (N'G432E4', N'37', N'10');
INSERT INTO product_size (article, size, quantity) VALUES (N'G432E4', N'38', N'5');
INSERT INTO product_size (article, size, quantity) VALUES (N'S213E3', N'41', N'3');
INSERT INTO product_size (article, size, quantity) VALUES (N'S213E3', N'42', N'3');
INSERT INTO product_size (article, size, quantity) VALUES (N'E482R4', N'40', N'6');
INSERT INTO product_size (article, size, quantity) VALUES (N'E482R4', N'41', N'8');
INSERT INTO product_size (article, size, quantity) VALUES (N'S634B5', N'42', N'0');
INSERT INTO product_size (article, size, quantity) VALUES (N'K345R4', N'43', N'3');
INSERT INTO product_size (article, size, quantity) VALUES (N'O754F4', N'37', N'9');
INSERT INTO product_size (article, size, quantity) VALUES (N'O754F4', N'38', N'9');
INSERT INTO product_size (article, size, quantity) VALUES (N'G531F4', N'38', N'4');
INSERT INTO product_size (article, size, quantity) VALUES (N'G531F4', N'39', N'5');
INSERT INTO product_size (article, size, quantity) VALUES (N'J542F5', N'41', N'0');
INSERT INTO product_size (article, size, quantity) VALUES (N'B431R5', N'42', N'5');
INSERT INTO product_size (article, size, quantity) VALUES (N'P764G4', N'38', N'10');
INSERT INTO product_size (article, size, quantity) VALUES (N'P764G4', N'39', N'5');
INSERT INTO product_size (article, size, quantity) VALUES (N'C436G5', N'39', N'4');
INSERT INTO product_size (article, size, quantity) VALUES (N'C436G5', N'40', N'5');
INSERT INTO product_size (article, size, quantity) VALUES (N'F427R5', N'37', N'5');
INSERT INTO product_size (article, size, quantity) VALUES (N'F427R5', N'38', N'6');
INSERT INTO product_size (article, size, quantity) VALUES (N'N457T5', N'38', N'6');
INSERT INTO product_size (article, size, quantity) VALUES (N'N457T5', N'39', N'7');
INSERT INTO product_size (article, size, quantity) VALUES (N'D364R4', N'37', N'5');
INSERT INTO product_size (article, size, quantity) VALUES (N'S326R5', N'42', N'7');
INSERT INTO product_size (article, size, quantity) VALUES (N'S326R5', N'43', N'8');
INSERT INTO product_size (article, size, quantity) VALUES (N'L754R4', N'38', N'7');
INSERT INTO product_size (article, size, quantity) VALUES (N'M542T5', N'42', N'3');
INSERT INTO product_size (article, size, quantity) VALUES (N'D268G5', N'36', N'6');
INSERT INTO product_size (article, size, quantity) VALUES (N'D268G5', N'37', N'6');
INSERT INTO product_size (article, size, quantity) VALUES (N'T324F5', N'38', N'5');
INSERT INTO product_size (article, size, quantity) VALUES (N'K358H6', N'41', N'2');
INSERT INTO product_size (article, size, quantity) VALUES (N'H535R5', N'37', N'3');
INSERT INTO product_size (article, size, quantity) VALUES (N'H535R5', N'38', N'4');

SET IDENTITY_INSERT pickup_point ON;
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'1', N'420151', N'г. Лесной', N'ул. Вишневая', N'32');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'2', N'125061', N'г. Лесной', N'ул. Подгорная', N'8');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'3', N'630370', N'г. Лесной', N'ул. Шоссейная', N'24');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'4', N'400562', N'г. Лесной', N'ул. Зеленая', N'32');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'5', N'614510', N'г. Лесной', N'ул. Маяковского', N'47');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'6', N'410542', N'г. Лесной', N'ул. Светлая', N'46');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'7', N'620839', N'г. Лесной', N'ул. Цветочная', N'8');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'8', N'443890', N'г. Лесной', N'ул. Коммунистическая', N'1');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'9', N'603379', N'г. Лесной', N'ул. Спортивная', N'46');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'10', N'603721', N'г. Лесной', N'ул. Гоголя', N'41');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'11', N'410172', N'г. Лесной', N'ул. Северная', N'13');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'12', N'614611', N'г. Лесной', N'ул. Молодежная', N'50');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'13', N'454311', N'г. Лесной', N'ул. Новая', N'19');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'14', N'660007', N'г. Лесной', N'ул. Октябрьская', N'19');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'15', N'603036', N'г. Лесной', N'ул. Садовая', N'4');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'16', N'394060', N'г. Лесной', N'ул. Фрунзе', N'43');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'17', N'410661', N'г. Лесной', N'ул. Школьная', N'50');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'18', N'625590', N'г. Лесной', N'ул. Коммунистическая', N'20');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'19', N'625683', N'г. Лесной', N'ул. 8 Марта', NULL);
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'20', N'450983', N'г. Лесной', N'ул. Комсомольская', N'26');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'21', N'394782', N'г. Лесной', N'ул. Чехова', N'3');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'22', N'603002', N'г. Лесной', N'ул. Дзержинского', N'28');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'23', N'450558', N'г. Лесной', N'ул. Набережная', N'30');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'24', N'344288', N'г. Лесной', N'ул. Чехова', N'1');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'25', N'614164', N'г. Лесной', N'ул. Степная', N'30');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'26', N'394242', N'г. Лесной', N'ул. Коммунистическая', N'43');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'27', N'660540', N'г. Лесной', N'ул. Солнечная', N'25');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'28', N'125837', N'г. Лесной', N'ул. Шоссейная', N'40');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'29', N'125703', N'г. Лесной', N'ул. Партизанская', N'49');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'30', N'625283', N'г. Лесной', N'ул. Победы', N'46');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'31', N'614753', N'г. Лесной', N'ул. Полевая', N'35');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'32', N'426030', N'г. Лесной', N'ул. Маяковского', N'44');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'33', N'450375', N'г. Лесной', N'ул. Клубная', N'44');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'34', N'625560', N'г. Лесной', N'ул. Некрасова', N'12');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'35', N'630201', N'г. Лесной', N'ул. Комсомольская', N'17');
INSERT INTO pickup_point (pickup_point_id, postal_code, city, street, house) VALUES (N'36', N'190949', N'г. Лесной', N'ул. Мичурина', N'26');
SET IDENTITY_INSERT pickup_point OFF;

SET IDENTITY_INSERT order_status ON;
INSERT INTO order_status (order_status_id, title) VALUES (N'1', N'Завершен');
INSERT INTO order_status (order_status_id, title) VALUES (N'2', N'Новый');
SET IDENTITY_INSERT order_status OFF;

SET IDENTITY_INSERT customer_order ON;
INSERT INTO customer_order (order_id, ordered_on, deliver_on, pickup_point_id, user_id, pickup_code, order_status_id) VALUES (N'1', N'2025-02-27', N'2025-04-20', N'1', N'4', N'901', N'1');
INSERT INTO customer_order (order_id, ordered_on, deliver_on, pickup_point_id, user_id, pickup_code, order_status_id) VALUES (N'2', N'2022-09-28', N'2025-04-21', N'11', N'1', N'902', N'1');
INSERT INTO customer_order (order_id, ordered_on, deliver_on, pickup_point_id, user_id, pickup_code, order_status_id) VALUES (N'3', N'2025-03-21', N'2025-04-22', N'2', N'2', N'903', N'1');
INSERT INTO customer_order (order_id, ordered_on, deliver_on, pickup_point_id, user_id, pickup_code, order_status_id) VALUES (N'4', N'2025-02-20', N'2025-04-23', N'11', N'3', N'904', N'1');
INSERT INTO customer_order (order_id, ordered_on, deliver_on, pickup_point_id, user_id, pickup_code, order_status_id) VALUES (N'5', N'2025-03-17', N'2025-04-24', N'2', N'4', N'905', N'1');
INSERT INTO customer_order (order_id, ordered_on, deliver_on, pickup_point_id, user_id, pickup_code, order_status_id) VALUES (N'6', N'2025-03-01', N'2025-04-25', N'15', N'1', N'906', N'1');
INSERT INTO customer_order (order_id, ordered_on, deliver_on, pickup_point_id, user_id, pickup_code, order_status_id) VALUES (N'7', N'2025-02-28', N'2025-04-26', N'3', N'2', N'907', N'1');
INSERT INTO customer_order (order_id, ordered_on, deliver_on, pickup_point_id, user_id, pickup_code, order_status_id) VALUES (N'8', N'2025-03-31', N'2025-04-27', N'19', N'3', N'908', N'2');
INSERT INTO customer_order (order_id, ordered_on, deliver_on, pickup_point_id, user_id, pickup_code, order_status_id) VALUES (N'9', N'2025-04-02', N'2025-04-28', N'5', N'4', N'909', N'2');
INSERT INTO customer_order (order_id, ordered_on, deliver_on, pickup_point_id, user_id, pickup_code, order_status_id) VALUES (N'10', N'2025-04-03', N'2025-04-29', N'19', N'4', N'910', N'2');
SET IDENTITY_INSERT customer_order OFF;

INSERT INTO order_item (order_id, article, quantity) VALUES (N'1', N'А112Т4', N'2');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'1', N'F635R4', N'2');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'2', N'H782T5', N'1');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'2', N'G783F5', N'1');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'3', N'J384T6', N'10');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'3', N'D572U8', N'10');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'4', N'F572H7', N'5');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'4', N'D329H3', N'4');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'5', N'А112Т4', N'2');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'5', N'F635R4', N'2');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'6', N'H782T5', N'1');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'6', N'G783F5', N'1');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'7', N'J384T6', N'10');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'7', N'D572U8', N'10');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'8', N'F572H7', N'5');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'8', N'D329H3', N'4');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'9', N'B320R5', N'5');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'9', N'G432E4', N'1');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'10', N'S213E3', N'5');
INSERT INTO order_item (order_id, article, quantity) VALUES (N'10', N'E482R4', N'5');
GO
