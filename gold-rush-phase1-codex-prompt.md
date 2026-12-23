# Gold Rush: Deep Frontier — Phase 1 Core Prototype

## Role and objective

คุณคือ Senior Game Developer, Full-stack Developer และ QA Engineer ให้ลงมือสร้าง Web Game Prototype ที่เล่นได้จริงชื่อ **Gold Rush: Deep Frontier** เป็นเกม Turn-based Competitive Mining Strategy ที่ได้รับแรงบันดาลใจจากการอนุมานแบบ Minesweeper ผสมการสำรวจสายแร่ การบริหาร AP การขนแร่ออกจากเหมือง และการตัดสินใจเสี่ยงหรือหยุด (Push Your Luck)

สร้างเกมต้นฉบับด้วยกราฟิกและ UI ของตัวเอง ห้ามคัดลอกหน้าจอ ภาพ เสียง แผนที่ หรือทรัพย์สินของเกมอื่น จุดประสงค์ของ Phase 1 คือพิสูจน์ว่า Core Gameplay สนุก เล่นจบได้จริง และรองรับทั้ง Solo กับ Online Multiplayer 2–5 คน ไม่ใช่ทำเกมเชิงพาณิชย์เต็มรูปแบบ

**ให้ลงมือเขียนไฟล์จริงและทดสอบจริงใน repository ปัจจุบัน ไม่ใช่ตอบเพียงแผนงาน, mockup, pseudocode หรือ code snippets**

ก่อนเริ่ม:
1. อ่าน AGENTS.md (หากมี), ตรวจสอบ repository, stack, โครงสร้างและข้อจำกัดที่มีอยู่ ห้ามลบงานเดิมที่ไม่เกี่ยวข้อง
2. วางแผนขั้นตอนสั้น ๆ แล้วเริ่ม implement ทันที หากเป็น repo ใหม่ให้ใช้ stack ด้านล่าง แต่ถ้ามี stack เดิมที่เข้ากันได้ ให้รักษา stack เดิมและแจ้งความแตกต่าง
3. ตัดสินใจเรื่องเล็กน้อยได้เอง บันทึก assumptions และเหตุผลไว้ใน README ไม่ต้องรอถามทุกครั้ง
4. ให้ทำจนถึง Definition of Done และรายงานสิ่งที่ทดสอบไม่ได้ตามจริง

## 1. Scope

### Required
- กระดานเหมืองแบบสุ่มจาก seed แบ่ง 3 ชั้นความลึก
- Dual Clue: Danger (สาธารณะ) และ Richness (ส่วนตัว)
- Turn-based, AP, ขุด, สำรวจ, ขนแร่, ขายแร่, อัปเกรดเครื่องมือแบบพื้นฐาน
- Push Your Luck: รถเข็นมีความจุจำกัดและเสี่ยงสูญเสียแร่จากช่องอันตราย
- ตลาดขายแร่ราคาคงที่
- แสดงคะแนนและจบเกมอย่างเป็นธรรม
- Solo Sandbox (เล่นคนเดียว), Solo vs basic AI 1–4 ตัว และ Online Multiplayer 2–5 คน
- สร้างห้อง/เข้าห้องด้วย Room Code, Lobby, Ready, Start, Reconnect, Rematch
- Responsive UI, ภาษาไทยเป็นค่าเริ่มต้น สลับ English ได้
- Docker Compose, README และ automated tests

### Out of scope (ห้าม implement ใน Phase 1)
Dynamic Market, Contracts, Mining Claims, Factions, Technology Tree หลายสาย, World Events, Campaign, Daily Challenge, Ranked, Account/Login, microtransactions, โรงถลุงแร่, การจ้างคนงาน, persistent player profiles, chat, public matchmaking, map editor, mobile native apps, artwork/animation ระดับ commercial production

## 2. Technology stack (สำหรับ repo ใหม่)

- Frontend: React + TypeScript + Vite + Tailwind CSS, lightweight state management ตามความจำเป็น
- Backend: Go + Fiber + WebSocket
- Game engine: pure Go package เป็นอิสระจาก transport; ใช้ engine เดียวในทุก mode
- Room/session storage: in-memory ฝั่ง server สำหรับ Phase 1, concurrent-safe; ห้ามใช้ browser เป็น authoritative state
- Tests: Go testing (รวม race test), frontend Vitest และ integration/E2E smoke test ด้วยเครื่องมือที่เหมาะกับ environment
- Deployment: Docker Compose โดยมี web และ backend; reverse proxy ผ่าน origin เดียว (/api และ /ws) เพื่อให้ web ใช้ relative URLs; Vite proxy ใน development
- ไม่ต้องใช้ Redis หรือ PostgreSQL ใน Phase 1 เพื่อให้ prototype รันง่าย แต่จัดขอบเขต storage ให้สามารถเปลี่ยนในอนาคตได้ ไม่ต้องสร้าง abstraction ซับซ้อนก่อนจำเป็น
- ใช้ dependency ที่เข้ากันได้และ lockfile จริง หลีกเลี่ยง dependency ที่หมดการดูแลเมื่อทราบ
- ห้าม hardcode credentials หรือ production URL; ใช้ environment variables และ .env.example

Suggested layout (ปรับได้ตาม repo):
    frontend/
    backend/
      cmd/server/
      internal/game/
      internal/room/
      internal/transport/
      internal/bot/
    docker-compose.yml
    .env.example
    README.md
    docs/GAME_RULES.md

## 3. Game modes and setup

| Mode | Human | AI | Rules |
|---|---:|---:|---|
| Solo Sandbox | 1 | 0 | 8 รอบ, เล่นคนเดียวตามกติกาปกติ, ได้ final score |
| Solo vs AI | 1 | 1–4 | ใช้ engine เดียวกับ multiplayer |
| Private Online | 2–5 | 0 | Lobby ด้วย room code, ไม่สมัครสมาชิก |

สำหรับ Phase 1 ไม่ต้องเติม bot ในห้องออนไลน์ (แต่ไม่จำเป็นต้องออกแบบให้ขยายไม่ได้)

ขนาดกระดาน columns × rows: solo 1 คน 8×9; 2 คน 8×9; 3 คน 10×9; 4 คน 12×9; 5 คน 14×9. จำนวนผู้เล่นหมายถึงคนและ bot รวมกัน. ทุก mode เล่นบน server เดียวกันและใช้กฎเดียวกัน. ทุกคนเริ่มด้วย 15 G, 4 AP ต่อเทิร์น, Basic Pickaxe, รถเข็นความจุ 4 หน่วย, คลังไม่จำกัด. เงินทั้งหมดเป็น integer และห้ามติดลบ.

- เกมมี 8 รอบ; รอบหนึ่งผู้เล่นทุกคนได้คนละ 1 เทิร์น
- สุ่มผู้เล่นคนแรกเมื่อเริ่มเกม และหมุนผู้เริ่มรอบไปคนถัดไปทุกครั้ง
- 4 AP ใหม่เมื่อเริ่มเทิร์น (ไม่มี AP สะสม)
- จบเทิร์นเองได้ หรือ auto-end เมื่อ AP เหลือ 0 หรือหมดเวลา 60 วินาที (ตั้งค่าได้ใน lobby; Solo Sandbox ไม่จำกัดเวลา)
- การกระทำต้อง atomic: ตรวจสอบทุกเงื่อนไขก่อนหัก AP/เงิน/แร่; rejected action ไม่เปลี่ยน game state
- เกมจบหลังทุกคนเล่นครบ 8 รอบเท่ากัน ไม่จบก่อนเพราะคะแนนถึงเป้าหมาย; หากไม่มีช่องขุดที่เข้าถึงได้ทั้งเกม ให้ยังคงใช้เทิร์นที่เหลือเพื่อ Extract/Trade ได้

## 4. Board and procedural generation

Grid coordinates row, col แบบ 0-based:
- rows 0–2 = Surface
- rows 3–5 = Deep
- rows 6–8 = Abyss

Tile types: empty, ore, hazard. สถานะ hidden / revealed. Tile ore มีแร่ชนิดเดียว 1 หน่วย; ไม่เกิด respawn; การขุดสำเร็จครั้งแรกเปิดเผย permanent tile และสร้าง public tunnel ถ้าเป็น safe tile. Hazard ที่เปิดแล้วไม่สามารถผ่านหรือขุดซ้ำ. ช่องเปิดเริ่มต้นเป็น empty ที่ปลอดภัยบนแถว 0 กระจาย 2–4 ตำแหน่งตามขนาด board ผู้เล่นทุกคนใช้ทางเข้าเหล่านี้ร่วมกัน.

Accessibility: ขุด hidden tile ได้เมื่อมี revealed safe tile ติดกันในแนวตั้งหรือแนวนอน (4-neighbor) เท่านั้น; clue ใช้เพื่อนบ้าน 8 ช่อง (รวมทแยง); นอกขอบกระดานไม่นับ. ไม่ต้องมีระบบเดินตัวละคร ไม่มี ownership, flag, claim หรือการแย่งพื้นที่ใน Phase 1.

ใช้ seeded PRNG ฝั่ง server, สร้างสายแร่ติดกัน 2–4 ช่องเป็น clusters ให้ความหมายกับการสำรวจ; แร่ไม่เดินตามรูปแบบที่ผู้เล่นทาย seed ได้. สุ่ม seed จริงด้วย secure random สำหรับ online; test fixture ส่ง seed ที่กำหนดได้ผ่าน server-side test only. ห้ามส่ง seed, hidden contents, generation metadata, RNG state ไป client ในระหว่างเกม รวมถึง debug responses.

Initial distribution (ปรับสมดุลผ่าน config, ค่าร้อยละเป็นเป้าหมาย; ใช้การปัดจำนวนให้ครบและจัดวางโดยไม่ซ้อน):
| Depth | Empty | Ore | Hazard |
|---|---:|---:|---:|
| Surface | 40% | 50% | 10% |
| Deep | 30% | 50% | 20% |
| Abyss | 25% | 45% | 30% |

Ore weights ในแต่ละชั้น (% ภายในกลุ่ม ore):
| Ore | Surface | Deep | Abyss |
|---|---:|---:|---:|
| Copper | 55 | 15 | 0 |
| Iron | 40 | 25 | 5 |
| Silver | 5 | 30 | 15 |
| Gold | 0 | 25 | 35 |
| Diamond | 0 | 5 | 30 |
| Aether Crystal | 0 | 0 | 15 |

Hazard: Phase 1 ใช้ Cave-In เพียงประเภทเดียว. ตรวจสอบ board ด้วย flood fill จาก entrances บน safe tiles และ regenerate แบบ bounded retries ถ้าไม่มีเส้นทาง safe ไปถึงแต่ละชั้น, ขาดแร่ Core ที่กำหนด (Copper/Iron/Gold/Diamond/Aether รวมทั้งเหมือง) หรือ safe tiles ที่เชื่อมถึงน้อยกว่า 85% ของ safe tiles ทั้งหมด. ถ้า retries หมดให้ใช้ fallback generator ที่สร้าง safe corridor และ validate; ห้าม infinite loop. ไม่ต้องรับประกันว่าเกมทุก seed แก้ได้โดยไม่เดา เพราะออกแบบให้มีความเสี่ยง.

## 5. Dual Clue (core USP)

เปิดช่อง safe แล้ว ทุกคนเห็น Danger clue = จำนวน hazard tiles ใน 8-neighborhood (รวม hazard ที่ถูกเปิดแล้ว). แสดง 0 อย่างชัดเจน. ผู้เล่นกด Survey ที่ revealed safe tile ใดก็ได้เพื่อใช้ 1 AP แล้วรับ Richness clue = จำนวน ore tiles ใน 8-neighborhood.

- Richness นับตำแหน่งที่เป็นแร่ตั้งแต่เริ่มเกม แม้แร่ถูกขุดไปแล้ว เพื่อให้ clue ไม่เปลี่ยน
- Danger และ Richness เป็นจำนวนช่อง ไม่ใช่จำนวนแร่หรือเปอร์เซ็นต์
- Danger public; Richness มีเพียงผู้ที่สำรวจตำแหน่งนั้นมองเห็นตลอดเกม
- การสำรวจช่องเดิมซ้ำสำหรับผู้เล่นคนเดียวกันให้ reject โดยไม่เสีย AP
- ข้อมูล ore type/outcome ที่ขุดแล้วเป็น public; rich clue ไม่เปิดเผยชนิดแร่
- ใช้ไอคอน + ตัวเลข + tooltip เพื่อแยก Danger/Richness; อย่าใช้สีเป็นสิ่งแยกเพียงอย่างเดียว
- ไม่มี auto-reveal ช่องเลข 0; การขุดยังคงใช้ AP เพื่อรักษา pacing

## 6. Actions & rules

| Action | AP | Rule |
|---|---:|---|
| MINE | 1–2 | ขุดช่อง hidden ที่เข้าถึงได้และ level ที่เครื่องมือรองรับ |
| SURVEY | 1 | รับ Richness ของ revealed safe tile |
| EXTRACT | 1 | ย้ายแร่ทั้งหมดจาก cart ไป warehouse; reject ถ้า cart ว่าง |
| SELL | 1 | ขายหลายชนิด/จำนวนพร้อมกันจาก warehouse ตามราคาคงที่; ตรวจทุกจำนวนก่อน commit |
| UPGRADE_PICKAXE | 1 | จ่ายเงินเพื่ออัปเกรดขั้นถัดไปเท่านั้น |
| END_TURN | 0 | จบเทิร์นทันที |

MINE:
- Surface 1 AP; Deep 2 AP; Abyss 2 AP
- Basic Pickaxe ขุด Surface; Steel Pickaxe ขุด Surface + Deep; Diamond Drill ขุดทุกชั้นและลด Deep เหลือ 1 AP
- ถ้า cart เต็ม ห้าม MINE ทุกชนิดก่อนกด EXTRACT (ไม่เช่นนั้นจะเกิดการ leak ชนิด tile จาก rejected action)
- empty: เปิดช่อง ไม่ได้แร่; ore: เปิดช่องและเพิ่ม ore 1 หน่วยใน cart
- hazard: เปิดช่อง, สูญเสีย floor(cart units / 2) หน่วย โดยสูญเสียแร่ราคาฐานสูงสุดก่อน (tie ใช้ลำดับ enum); ไม่มีเงินติดลบ ไม่เสียชีวิต ไม่ออกจากเกม; AP ของการขุดยังถูกใช้ตามปกติ. แร่ใน warehouse ปลอดภัย
- จบเทิร์นแล้ว cart ยังคงอยู่; สามารถขนออกทีหลังได้
- แสดงผลเหตุการณ์ขุดที่เกิดขึ้นจริงใน activity log

UPGRADE:
| Tool | Cost |
|---|---:|
| Basic Pickaxe | เริ่มต้น ฟรี |
| Steel Pickaxe | 18 G |
| Diamond Drill | 35 G เพิ่มจาก Steel |

Phase 1 ใช้เงินซื้ออย่างเดียวเพื่อทดสอบการปลดล็อกเหมือง ไม่ใช้แร่เป็นวัตถุดิบ; ไม่มีการซื้อขาย tool มือสอง ไม่มี upgrade ทางอื่น. แสดง tool level, เงื่อนไข depth และราคาใน UI.

Fixed price (G ต่อหน่วย): Copper 3, Iron 5, Silver 8, Gold 12, Diamond 20, Aether Crystal 30. ขายได้เมื่ออยู่ใน warehouse เท่านั้น; ไม่ซื้อแร่จากตลาดใน Phase 1. ห้ามส่งจำนวนติดลบ/NaN/float/เกิน stock หรือขายจำนวน 0 ทั้งหมด.

## 7. Final scoring

Score = cash + floor(total warehouse base value × 0.5) + floor(total G actually spent on pickaxe upgrades × 0.5).
- cart value = 0 ตอนจบเกม (เตือนผู้เล่นในรอบสุดท้าย)
- สิ้นสุดเกม lock action ทั้งหมด ยกเว้นการดูผลและ rematch
- เรียง score จากสูงไปต่ำ; หากเสมอให้ดูเงินสดสูงกว่า; ถ้ายังเท่ากันให้ครองอันดับร่วม ไม่ใช้ลำดับ seat เป็นตัวตัดสิน
- Solo Sandbox แสดง final score, ores mined, hazards hit, AP used และรายละเอียดคะแนน; ไม่มี AI จำลองหรือเงื่อนไขชนะปลอม
- Multiplayer/AI แสดง standings และ breakdown คะแนนทุกคน

## 8. UI/UX design

Art direction: original Western Steampunk + Fantasy, board-game-inspired, charcoal stone, warm brass, wood accents, ore colors, clean readable typography. ทำให้ดูเหมือนเกมที่เล่นได้จริง ไม่ใช่ admin dashboard. ใช้ CSS, original procedural textures และไอคอนที่มีสิทธิ์ใช้; ไม่ต้องใช้ external paid API. ให้ความสำคัญกับความชัดเจนของกระดานมากกว่าภาพตกแต่ง. ไม่ใช้ copyrighted game assets.

Required screens:
1. Home: ชื่อเกม, Solo Sandbox, Play vs AI (เลือก bot 1–4), Create Room, Join Room, How to Play, TH/EN.
2. Lobby: display name, room code/copy, seats, Ready, host-only Start, leave, configurable turn timer; require 2–5 online players และทุกคน ready; host migration ถ้า host ออกจาก lobby; ปฏิเสธห้องเต็มหรือเริ่มแล้วสำหรับผู้เล่นใหม่. Solo start ได้เลย.
3. Game: top bar รอบ/เทิร์น/เวลา/AP; player cards สถานะ online และ current turn; กระดาน 3 ชั้นพร้อม depth headers; responsive pan/scroll/zoom ถ้าจำเป็น; action mode Mine/Survey; actionable cells highlight; detail panel/tooltip แสดง clue และเหตุผลที่ทำไม่ได้; private cart and warehouse; sell dialog พร้อม quantities และราคาทั้งหมด; upgrade panel; extract/end turn; recent activity log; quick rules และ status toasts.
4. Game Over: standings, score breakdown, สถิติ, Rematch / Back Home. Rematch ต้องสร้าง game state/seed ใหม่ ไม่สืบทอดทรัพยากร; กลับเข้า lobby และ ready ใหม่ก่อนเริ่ม online.

Interaction:
- คลิก/แตะ tile ตาม action mode; ใช้ dialog เฉพาะเมื่อจำเป็น; ห้าม double submit หรือแสดงว่าขุดสำเร็จก่อน server ยืนยัน
- แสดง cost และ disabled reason ก่อนกด action; ข้อมูลอันตรายที่ยังซ่อนอยู่ต้องไม่ leak ผ่าน disabled state
- เห็น Danger และ Richness ด้วยสัญลักษณ์ที่ต่างกัน; tile ที่ไม่เคย survey ให้แสดง ? ไม่ใช่ 0
- รองรับ mobile touch target ประมาณ 44 px และ horizontal board scroll แทนการทำ tile เล็กเกินไป; desktop 1440 px และ mobile 390 px
- รองรับ keyboard navigation/focus, aria labels, contrast, reduced motion; ไม่ใช้สีอย่างเดียวบอกสถานะ
- TH/EN ผ่าน message dictionary, format numbers ชัดเจน; G เป็นสกุลเงินในเกม
- มี loading, reconnecting, room-not-found, room-full, invalid-action, timeout และ server-disconnected state ที่เข้าใจได้
- สร้างภาพประกอบ/เสียงเป็น optional เท่านั้น ไม่ให้เป็น blocker; เกมต้องเล่นได้แม้ปิดเสียง

## 9. Multiplayer architecture & transport

Server authoritative: client ส่ง intent เท่านั้น. Server validate, mutate engine state, serialize view เฉพาะผู้เล่น แล้ว broadcast ผ่าน WebSocket. ห้ามเชื่อ AP/score/timestamp/price/turn/ore type ที่ client ส่งมา.

Suggested HTTP endpoints (ปรับ naming ได้):
- POST /api/rooms (create; mode/name/options)
- POST /api/rooms/:code/join (join; name)
- POST /api/rooms/:code/reconnect (resume using player credential)
- GET /api/health
- GET /ws (upgrade หลัง authenticate room/player session)

Room code: สุ่ม 6 ตัวอักษร/ตัวเลขแบบ case-insensitive, ลดตัวที่อ่านสับสน, collision-safe; room code ไม่ใช่ credential. Server สร้าง opaque player/session token ด้วย cryptographically secure random; เก็บใน browser session storage หรือ HttpOnly cookie ที่เหมาะกับ transport; ห้ามส่ง token ไปยังผู้เล่นอื่น, activity logs, URL query string หรือ application log. ถ้าใช้ first WebSocket message authenticate ให้ปิด connection ที่ไม่ authenticate ภายในระยะเวลาสั้น.

Client action example:
    {"type":"action","requestId":"uuid","expectedVersion":12,"action":{"type":"MINE","row":2,"col":3}}

Server messages: snapshot (versioned player-specific view), action_result (requestId, accepted/error code), lobby_update, game_over, connection/status/error. ใช้ schema/type ชัดเจน, มี max message size, validate JSON, bounded strings/arrays. Snapshot version เพิ่มเมื่อเกิดเกม state transition; reject stale state หรือส่ง authoritative snapshot เพื่อ resync; duplicate requestId ต้องไม่ประมวลผล action ซ้ำ. Turn timeout ฝั่ง server, disconnect ไม่หยุด clock ใน multiplayer; เมื่อหมดเวลา auto-end. Reconnect เข้า seat เดิมด้วย credential และ snapshot ล่าสุด; ไม่ reset AP หรือคะแนน. ปฏิเสธผู้เล่นใหม่หลังเริ่มเกม. Reconnect token ใช้กับห้องและ seat เท่านั้น.

Concurrent safety: serialize game mutations ต่อ room (mutex หรือ event loop), timers/bots วิ่งผ่าน action validation ที่เดียวกัน, ไม่ถือ lock ระหว่าง network IO, ป้องกัน race ระหว่าง timeout, end-turn, bot และ reconnect. Cleanup idle rooms และ timer goroutines; ระบุ TTL ที่เหมาะกับ prototype (เช่น lobby 30 นาที, เกมจบ 15 นาที, เกม active ไม่ถูกลบเพราะไม่มี action ชั่วคราว). รัน single instance เท่านั้น; server restart จะเสียห้อง/เกม ซึ่งต้องระบุใน README และ UI ให้ชัด.

Public view:
- board dimensions, depth, revealed tile contents, public clues/lobby roster, active player, round, remaining time, public tool level, public activity
- อาจแสดงเงินสด/จำนวนแร่รวมของคู่แข่งได้ตาม UI แต่ห้ามส่งชนิดและจำนวนแร่แต่ละชนิดใน cart/warehouse ของคู่แข่งระหว่างเกม
Private view:
- own cart/warehouse, AP, own survey results, own cash, valid public-reason actions, session metadata ที่จำเป็น
- ห้าม serialize engine struct โดยตรง; ทำ DTO/player view โดยเฉพาะ; ตรวจ hidden tile และ private clue leakage ใน automated tests
Final results: แสดง score breakdown ของทุกคนได้หลังเกมจบ แต่ไม่ต้องเผย seed/token.

Security basics: same-origin policy/validate WebSocket Origin, rate limit create/join/actions, input validation, no unsafe HTML, no credentials in logs, HTTPS/WSS ผ่าน reverse proxy สำหรับ deployment จริง. ห้ามอ้างว่าพร้อม production โดยไม่มี security/load tests.

## 10. Basic AI

AI เป็น server-side bot ใช้ public game snapshot และ private view ของตัวเองเท่านั้น ห้าม access hidden board, seed, opponent survey/inventory หรือ hidden outcomes. ใช้ Game Engine action validation เดียวกับ human. heuristic strategy:
- หาก cart เต็ม หรือ cart value สูงเทียบกับ AP ที่เหลือ ให้ Extract
- เมื่อ warehouse มีแร่และมีเหตุผลในการ cash out ให้ Sell
- อัปเกรดเมื่อมีเงินและคุ้มประโยชน์ในรอบที่เหลือ
- เลือก mine frontier โดยประเมิน danger จาก clue ลบ hazard ที่เปิดแล้ว และ richness จาก clue ลบ ore ที่เปิดแล้ว; ให้คะแนนความเสี่ยงและ expected yield แบบ heuristic ไม่จำเป็นต้อง exact probabilistic solver
- หากข้อมูลไม่พอ ให้ survey หรือขุดโดยใช้ heuristic ไม่อ่านความจริงของ tile
- ใช้ END_TURN เมื่อไม่มี action ที่ทำได้; จำกัดจำนวน steps และเวลาเพื่อป้องกัน bot loop
- มีการหน่วงสั้น ๆ ที่ configurable สำหรับ UX และทดสอบโดยไม่หน่วง
- ไม่ต้องสร้าง AI personality/ระดับ Expert ใน Phase 1; basic AI ระดับเดียวเล่นจบเกมจริงก็เพียงพอ

## 11. Tests and acceptance criteria

Implement automated tests อย่างน้อย:
- Generator deterministic same seed, different seeds vary; distribution/entrance/connected paths validation, many seeds, bounded retries.
- Danger/Richness exact counts (edge/corner, revealed hazards and extracted ore still counted); no diagonal access.
- Valid/invalid action: AP, turn, depth, cart full, mine already revealed, survey duplicate, money/inventory boundary, sell atomic, upgrade order, end turn.
- Hazard floor loss highest base value first; no warehouse loss; persistent cart across turn.
- Round rotation, timer race with action, 8 rounds, same number of turns, score/ties and game over lock.
- Private player views: no hidden ore/hazard type, seed/token, opponent rich clue, opponent inventory leakage; error responses do not disclose hidden data.
- Online room lifecycle: create/join, 2 and 5 clients, reject 6th/duplicate seat/new player after start, host authorization, ready, reconnect after disconnect, invalid token, duplicate requestId, stale version, versioned snapshots.
- Bots complete turns with valid actions and can finish full game; bot logic accepts only player-visible data.
- Solo game full flow: mine → survey → extract → sell → upgrade → end turn → final score.
- UI smoke: desktop/mobile, create and join via two independent browser contexts (not merely two simulated player panels in one browser), see synced state, reconnect and resume.

Run Go tests + race test, frontend lint/typecheck/tests/build, Docker Compose config and actual startup/smoke where environment allows. Test actual browser UI if available through Playwright or equivalent. Fix issues rather than suppress failing tests. ถ้า environment จำกัด Docker/browser/network ให้ระบุคำสั่งที่ไม่ได้ทดสอบและสาเหตุ ห้าม claim ว่าผ่านโดยไม่ได้ run.

Definition of Done:
- Fresh clone สามารถเริ่มผ่าน documented commands หรือ Docker Compose ได้
- ผู้เล่นคนเดียวและ vs AI เล่นครบเกมได้จริง
- ผู้เล่นจริง 2–5 คนต่าง browser เข้าห้องเดียวกันและเล่นได้ โดย server เป็นผู้ตรวจสอบ state
- Core actions, clues, push-your-luck, fixed market, progression และ scoring ตรงกติกา
- ไม่มี mock backend, fake multiplayer, dummy buttons, hardcoded result, TODO ในเส้นทางหลัก
- ไม่มี hidden game information ส่งไป client ระหว่างเล่น
- README มีวิธีติดตั้ง/run/test, ports/env, architecture, how to play, assumptions, limitations
- docs/GAME_RULES.md สอดคล้องกับ implementation; balance config รวมในที่เดียวปรับได้ง่าย

## 12. Delivery and implementation order

1. Inspect repo and establish runnable scaffolding.
2. Implement rules engine, generator, views, scoring, unit tests FIRST.
3. Implement server rooms/session/WebSocket, turn timer, reconnect, integration tests.
4. Implement basic bot through visible views and same actions.
5. Implement complete UI (solo and real online), bilingual labels, responsive states.
6. Integrate Docker Compose / reverse proxy / environment config.
7. Execute builds, tests, smoke flows and resolve failures.
8. Provide concise final report: files changed, what works, run commands, test results, remaining limitations, and Phase 2 recommendations without implementing them.

**Start implementing now. Do not stop after generating a plan or mockup. Prefer a small fully functioning game over many incomplete systems.**
