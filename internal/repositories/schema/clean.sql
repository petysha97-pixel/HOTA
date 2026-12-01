-- Чистая тестовая база НОТЫ. Только схема и публичные справочники.
-- Пользователи, проекты, приглашения, уведомления и сообщения сюда не экспортируются.

CREATE TABLE roles (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE stacks (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE users (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    Email      TEXT UNIQUE NOT NULL,
    Password   TEXT NOT NULL,
    Nickname   TEXT UNIQUE NOT NULL,
    Name       TEXT NOT NULL DEFAULT '',
    Rolle      TEXT NOT NULL,
    Grade      TEXT NOT NULL DEFAULT '',
    about      TEXT,
    Create_add DATETIME DEFAULT CURRENT_TIMESTAMP,
    Update_add DATETIME DEFAULT CURRENT_TIMESTAMP
, token_version INTEGER NOT NULL DEFAULT 1 CHECK(token_version >= 1));

CREATE TABLE user_stacks (
    user_id     INTEGER NOT NULL,
    stack_id    INTEGER NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (user_id, stack_id),
    FOREIGN KEY (user_id)  REFERENCES users(id)  ON DELETE CASCADE,
    FOREIGN KEY (stack_id) REFERENCES stacks(id) ON DELETE CASCADE
);

CREATE TABLE projects (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    name        TEXT NOT NULL,
    description TEXT NOT NULL,
    owner_id    INTEGER NOT NULL,
    privacy     TEXT NOT NULL DEFAULT 'public',
    status      TEXT NOT NULL DEFAULT 'draft',
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP, repo TEXT NOT NULL DEFAULT '',
    FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE slots (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id  INTEGER NOT NULL,
    name        TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    rolle       TEXT NOT NULL,
    user_id     INTEGER,
    status      TEXT NOT NULL DEFAULT 'open',
    created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id)    REFERENCES users(id)    ON DELETE SET NULL
);

CREATE TABLE slot_stacks (
    slot_id  INTEGER NOT NULL,
    stack_id INTEGER NOT NULL,
    PRIMARY KEY (slot_id, stack_id),
    FOREIGN KEY (slot_id)  REFERENCES slots(id)  ON DELETE CASCADE,
    FOREIGN KEY (stack_id) REFERENCES stacks(id) ON DELETE CASCADE
);

CREATE TABLE applicationsSlot (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    slot_id    INTEGER NOT NULL,
    user_id    INTEGER NOT NULL,
    status     TEXT NOT NULL DEFAULT 'pending',
    message    TEXT NOT NULL DEFAULT '',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME,
    FOREIGN KEY (slot_id) REFERENCES slots(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    UNIQUE (slot_id, user_id)
);

CREATE TABLE invites (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    slot_id    INTEGER NOT NULL,
    user_id    INTEGER NOT NULL,
    status     TEXT NOT NULL DEFAULT 'pending',
    message    TEXT NOT NULL DEFAULT '',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (slot_id) REFERENCES slots(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE notifications (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id    INTEGER NOT NULL,
    text       TEXT NOT NULL,
    project_id INTEGER,
    is_read    INTEGER NOT NULL DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id)    REFERENCES users(id)    ON DELETE CASCADE,
    FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE SET NULL
);

-- Справочник roles
INSERT INTO roles(id,name) VALUES(1,'Backend');
INSERT INTO roles(id,name) VALUES(2,'Frontend');
INSERT INTO roles(id,name) VALUES(3,'Fullstack');
INSERT INTO roles(id,name) VALUES(4,'DevOps');
INSERT INTO roles(id,name) VALUES(5,'Mobile');
INSERT INTO roles(id,name) VALUES(6,'QA');
INSERT INTO roles(id,name) VALUES(7,'Design');
INSERT INTO roles(id,name) VALUES(8,'iOS');
INSERT INTO roles(id,name) VALUES(9,'Android');
INSERT INTO roles(id,name) VALUES(10,'GameDev');
INSERT INTO roles(id,name) VALUES(11,'Embedded');
INSERT INTO roles(id,name) VALUES(12,'1C');
INSERT INTO roles(id,name) VALUES(13,'Blockchain');
INSERT INTO roles(id,name) VALUES(14,'SRE');
INSERT INTO roles(id,name) VALUES(15,'DBA');
INSERT INTO roles(id,name) VALUES(16,'System Administrator');
INSERT INTO roles(id,name) VALUES(17,'Security');
INSERT INTO roles(id,name) VALUES(18,'QA Automation');
INSERT INTO roles(id,name) VALUES(19,'Data Scientist');
INSERT INTO roles(id,name) VALUES(20,'Data Engineer');
INSERT INTO roles(id,name) VALUES(21,'Data Analyst');
INSERT INTO roles(id,name) VALUES(22,'ML Engineer');
INSERT INTO roles(id,name) VALUES(23,'UI/UX Designer');
INSERT INTO roles(id,name) VALUES(24,'System Analyst');
INSERT INTO roles(id,name) VALUES(25,'Business Analyst');
INSERT INTO roles(id,name) VALUES(26,'Product Manager');
INSERT INTO roles(id,name) VALUES(27,'Project Manager');
INSERT INTO roles(id,name) VALUES(28,'Tech Lead');
INSERT INTO roles(id,name) VALUES(29,'Architect');

-- Справочник stacks
INSERT INTO stacks(id,name) VALUES(1,'Go');
INSERT INTO stacks(id,name) VALUES(2,'Python');
INSERT INTO stacks(id,name) VALUES(3,'TypeScript');
INSERT INTO stacks(id,name) VALUES(4,'JavaScript');
INSERT INTO stacks(id,name) VALUES(5,'Java');
INSERT INTO stacks(id,name) VALUES(6,'Kotlin');
INSERT INTO stacks(id,name) VALUES(7,'Swift');
INSERT INTO stacks(id,name) VALUES(8,'C');
INSERT INTO stacks(id,name) VALUES(9,'C++');
INSERT INTO stacks(id,name) VALUES(10,'C#');
INSERT INTO stacks(id,name) VALUES(11,'Rust');
INSERT INTO stacks(id,name) VALUES(12,'PHP');
INSERT INTO stacks(id,name) VALUES(13,'Ruby');
INSERT INTO stacks(id,name) VALUES(14,'Dart');
INSERT INTO stacks(id,name) VALUES(15,'Scala');
INSERT INTO stacks(id,name) VALUES(16,'Elixir');
INSERT INTO stacks(id,name) VALUES(17,'Lua');
INSERT INTO stacks(id,name) VALUES(18,'R');
INSERT INTO stacks(id,name) VALUES(19,'Solidity');
INSERT INTO stacks(id,name) VALUES(20,'1C');
INSERT INTO stacks(id,name) VALUES(21,'Bash');
INSERT INTO stacks(id,name) VALUES(22,'SQL');
INSERT INTO stacks(id,name) VALUES(23,'HTML');
INSERT INTO stacks(id,name) VALUES(24,'CSS');
INSERT INTO stacks(id,name) VALUES(25,'Sass');
INSERT INTO stacks(id,name) VALUES(26,'React');
INSERT INTO stacks(id,name) VALUES(27,'Vue');
INSERT INTO stacks(id,name) VALUES(28,'Angular');
INSERT INTO stacks(id,name) VALUES(29,'Svelte');
INSERT INTO stacks(id,name) VALUES(30,'Next.js');
INSERT INTO stacks(id,name) VALUES(31,'Nuxt');
INSERT INTO stacks(id,name) VALUES(32,'Redux');
INSERT INTO stacks(id,name) VALUES(33,'RxJS');
INSERT INTO stacks(id,name) VALUES(34,'Tailwind CSS');
INSERT INTO stacks(id,name) VALUES(35,'Bootstrap');
INSERT INTO stacks(id,name) VALUES(36,'Material UI');
INSERT INTO stacks(id,name) VALUES(37,'Webpack');
INSERT INTO stacks(id,name) VALUES(38,'Vite');
INSERT INTO stacks(id,name) VALUES(39,'Storybook');
INSERT INTO stacks(id,name) VALUES(40,'Three.js');
INSERT INTO stacks(id,name) VALUES(41,'D3.js');
INSERT INTO stacks(id,name) VALUES(42,'WebSockets');
INSERT INTO stacks(id,name) VALUES(43,'WebRTC');
INSERT INTO stacks(id,name) VALUES(44,'PWA');
INSERT INTO stacks(id,name) VALUES(45,'Electron');
INSERT INTO stacks(id,name) VALUES(46,'Node.js');
INSERT INTO stacks(id,name) VALUES(47,'NestJS');
INSERT INTO stacks(id,name) VALUES(48,'Express');
INSERT INTO stacks(id,name) VALUES(49,'Fastify');
INSERT INTO stacks(id,name) VALUES(50,'Django');
INSERT INTO stacks(id,name) VALUES(51,'Flask');
INSERT INTO stacks(id,name) VALUES(52,'FastAPI');
INSERT INTO stacks(id,name) VALUES(53,'Celery');
INSERT INTO stacks(id,name) VALUES(54,'SQLAlchemy');
INSERT INTO stacks(id,name) VALUES(55,'Spring Boot');
INSERT INTO stacks(id,name) VALUES(56,'Hibernate');
INSERT INTO stacks(id,name) VALUES(57,'.NET');
INSERT INTO stacks(id,name) VALUES(58,'ASP.NET Core');
INSERT INTO stacks(id,name) VALUES(59,'Entity Framework');
INSERT INTO stacks(id,name) VALUES(60,'Laravel');
INSERT INTO stacks(id,name) VALUES(61,'Symfony');
INSERT INTO stacks(id,name) VALUES(62,'Ruby on Rails');
INSERT INTO stacks(id,name) VALUES(63,'Gin');
INSERT INTO stacks(id,name) VALUES(64,'Echo');
INSERT INTO stacks(id,name) VALUES(65,'Fiber');
INSERT INTO stacks(id,name) VALUES(66,'GORM');
INSERT INTO stacks(id,name) VALUES(67,'gRPC');
INSERT INTO stacks(id,name) VALUES(68,'REST API');
INSERT INTO stacks(id,name) VALUES(69,'GraphQL');
INSERT INTO stacks(id,name) VALUES(70,'OpenAPI');
INSERT INTO stacks(id,name) VALUES(71,'Protobuf');
INSERT INTO stacks(id,name) VALUES(72,'JWT');
INSERT INTO stacks(id,name) VALUES(73,'OAuth 2.0');
INSERT INTO stacks(id,name) VALUES(74,'Keycloak');
INSERT INTO stacks(id,name) VALUES(75,'Prisma');
INSERT INTO stacks(id,name) VALUES(76,'TypeORM');
INSERT INTO stacks(id,name) VALUES(77,'PostgreSQL');
INSERT INTO stacks(id,name) VALUES(78,'MySQL');
INSERT INTO stacks(id,name) VALUES(79,'SQLite');
INSERT INTO stacks(id,name) VALUES(80,'Microsoft SQL Server');
INSERT INTO stacks(id,name) VALUES(81,'Oracle Database');
INSERT INTO stacks(id,name) VALUES(82,'MongoDB');
INSERT INTO stacks(id,name) VALUES(83,'Redis');
INSERT INTO stacks(id,name) VALUES(84,'ClickHouse');
INSERT INTO stacks(id,name) VALUES(85,'Elasticsearch');
INSERT INTO stacks(id,name) VALUES(86,'Cassandra');
INSERT INTO stacks(id,name) VALUES(87,'Firebase');
INSERT INTO stacks(id,name) VALUES(88,'Supabase');
INSERT INTO stacks(id,name) VALUES(89,'Neo4j');
INSERT INTO stacks(id,name) VALUES(90,'Kafka');
INSERT INTO stacks(id,name) VALUES(91,'RabbitMQ');
INSERT INTO stacks(id,name) VALUES(92,'NATS');
INSERT INTO stacks(id,name) VALUES(93,'Docker');
INSERT INTO stacks(id,name) VALUES(94,'Docker Compose');
INSERT INTO stacks(id,name) VALUES(95,'Kubernetes');
INSERT INTO stacks(id,name) VALUES(96,'Helm');
INSERT INTO stacks(id,name) VALUES(97,'CI/CD');
INSERT INTO stacks(id,name) VALUES(98,'GitLab CI');
INSERT INTO stacks(id,name) VALUES(99,'GitHub Actions');
INSERT INTO stacks(id,name) VALUES(100,'Jenkins');
INSERT INTO stacks(id,name) VALUES(101,'Terraform');
INSERT INTO stacks(id,name) VALUES(102,'Ansible');
INSERT INTO stacks(id,name) VALUES(103,'Linux');
INSERT INTO stacks(id,name) VALUES(104,'Nginx');
INSERT INTO stacks(id,name) VALUES(105,'Git');
INSERT INTO stacks(id,name) VALUES(106,'AWS');
INSERT INTO stacks(id,name) VALUES(107,'Google Cloud');
INSERT INTO stacks(id,name) VALUES(108,'Microsoft Azure');
INSERT INTO stacks(id,name) VALUES(109,'Yandex Cloud');
INSERT INTO stacks(id,name) VALUES(110,'Prometheus');
INSERT INTO stacks(id,name) VALUES(111,'Grafana');
INSERT INTO stacks(id,name) VALUES(112,'ELK Stack');
INSERT INTO stacks(id,name) VALUES(113,'Sentry');
INSERT INTO stacks(id,name) VALUES(114,'OpenTelemetry');
INSERT INTO stacks(id,name) VALUES(115,'Compose');
INSERT INTO stacks(id,name) VALUES(116,'SwiftUI');
INSERT INTO stacks(id,name) VALUES(117,'UIKit');
INSERT INTO stacks(id,name) VALUES(118,'Android SDK');
INSERT INTO stacks(id,name) VALUES(119,'Flutter');
INSERT INTO stacks(id,name) VALUES(120,'React Native');
INSERT INTO stacks(id,name) VALUES(121,'Kotlin Multiplatform');
INSERT INTO stacks(id,name) VALUES(122,'NumPy');
INSERT INTO stacks(id,name) VALUES(123,'Pandas');
INSERT INTO stacks(id,name) VALUES(124,'scikit-learn');
INSERT INTO stacks(id,name) VALUES(125,'TensorFlow');
INSERT INTO stacks(id,name) VALUES(126,'PyTorch');
INSERT INTO stacks(id,name) VALUES(127,'Keras');
INSERT INTO stacks(id,name) VALUES(128,'Hugging Face');
INSERT INTO stacks(id,name) VALUES(129,'LangChain');
INSERT INTO stacks(id,name) VALUES(130,'OpenAI API');
INSERT INTO stacks(id,name) VALUES(131,'LLM');
INSERT INTO stacks(id,name) VALUES(132,'RAG');
INSERT INTO stacks(id,name) VALUES(133,'OpenCV');
INSERT INTO stacks(id,name) VALUES(134,'Jupyter');
INSERT INTO stacks(id,name) VALUES(135,'Airflow');
INSERT INTO stacks(id,name) VALUES(136,'Apache Spark');
INSERT INTO stacks(id,name) VALUES(137,'dbt');
INSERT INTO stacks(id,name) VALUES(138,'Power BI');
INSERT INTO stacks(id,name) VALUES(139,'Tableau');
INSERT INTO stacks(id,name) VALUES(140,'Excel');
INSERT INTO stacks(id,name) VALUES(141,'Jest');
INSERT INTO stacks(id,name) VALUES(142,'Vitest');
INSERT INTO stacks(id,name) VALUES(143,'Cypress');
INSERT INTO stacks(id,name) VALUES(144,'Playwright');
INSERT INTO stacks(id,name) VALUES(145,'Selenium');
INSERT INTO stacks(id,name) VALUES(146,'Appium');
INSERT INTO stacks(id,name) VALUES(147,'pytest');
INSERT INTO stacks(id,name) VALUES(148,'JUnit');
INSERT INTO stacks(id,name) VALUES(149,'Postman');
INSERT INTO stacks(id,name) VALUES(150,'JMeter');
INSERT INTO stacks(id,name) VALUES(151,'k6');
INSERT INTO stacks(id,name) VALUES(152,'Allure');
INSERT INTO stacks(id,name) VALUES(153,'OWASP');
INSERT INTO stacks(id,name) VALUES(154,'Burp Suite');
INSERT INTO stacks(id,name) VALUES(155,'Wireshark');
INSERT INTO stacks(id,name) VALUES(156,'Unity');
INSERT INTO stacks(id,name) VALUES(157,'Unreal Engine');
INSERT INTO stacks(id,name) VALUES(158,'Godot');
INSERT INTO stacks(id,name) VALUES(159,'Blender');
INSERT INTO stacks(id,name) VALUES(160,'Figma');
INSERT INTO stacks(id,name) VALUES(161,'Photoshop');
INSERT INTO stacks(id,name) VALUES(162,'Adobe Illustrator');
INSERT INTO stacks(id,name) VALUES(163,'After Effects');
INSERT INTO stacks(id,name) VALUES(164,'Framer');
INSERT INTO stacks(id,name) VALUES(165,'Tilda');
INSERT INTO stacks(id,name) VALUES(166,'Miro');
INSERT INTO stacks(id,name) VALUES(167,'Arduino');
INSERT INTO stacks(id,name) VALUES(168,'Raspberry Pi');
INSERT INTO stacks(id,name) VALUES(169,'STM32');
INSERT INTO stacks(id,name) VALUES(170,'FreeRTOS');
INSERT INTO stacks(id,name) VALUES(171,'Qt');
INSERT INTO stacks(id,name) VALUES(172,'Ethereum');
INSERT INTO stacks(id,name) VALUES(173,'TON');
INSERT INTO stacks(id,name) VALUES(174,'WordPress');
INSERT INTO stacks(id,name) VALUES(175,'1C-Bitrix');
INSERT INTO stacks(id,name) VALUES(176,'Jira');
INSERT INTO stacks(id,name) VALUES(177,'Confluence');
INSERT INTO stacks(id,name) VALUES(178,'Notion');
INSERT INTO stacks(id,name) VALUES(179,'BPMN');
INSERT INTO stacks(id,name) VALUES(180,'UML');
INSERT INTO stacks(id,name) VALUES(181,'Microservices');
INSERT INTO stacks(id,name) VALUES(182,'DDD');
INSERT INTO stacks(id,name) VALUES(183,'Clean Architecture');
INSERT INTO stacks(id,name) VALUES(184,'TDD');
INSERT INTO stacks(id,name) VALUES(185,'System Design');
INSERT INTO stacks(id,name) VALUES(186,'Highload');


INSERT INTO stacks(id,name) VALUES(187,'htmx');
INSERT INTO stacks(id,name) VALUES(188,'Caddy');
INSERT INTO stacks(id,name) VALUES(189,'SvelteKit');

INSERT INTO roles(id,name) VALUES(30,'Systems Programming');

CREATE TABLE IF NOT EXISTS project_images (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 data BLOB NOT NULL CHECK(length(data) <= 2097152),
 width INTEGER NOT NULL, height INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS project_images_project ON project_images(project_id,id);

CREATE TABLE IF NOT EXISTS project_comments (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
 text TEXT NOT NULL CHECK(length(text) BETWEEN 1 AND 500),
 created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);
CREATE INDEX IF NOT EXISTS project_comments_page ON project_comments(project_id,id);
CREATE TABLE IF NOT EXISTS project_reactions (
 project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 PRIMARY KEY(project_id,user_id)
);
