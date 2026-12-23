# Gold Rush · Deep Frontier

เกมขุดแร่ผลัดกันเล่น 8 รอบ ภาษาไทยเป็นค่าเริ่มต้น เปลี่ยนเป็น English ได้จากแถบบน เกมทุกโหมดต้องเชื่อมกับเซิร์ฟเวอร์

## เริ่มเกมด้วย Docker Compose

ติดตั้ง Docker พร้อม Compose และเปิด daemon จากโฟลเดอร์รากรัน

```
docker compose config --quiet
docker compose up -d --build
```

เปิด [หน้าเกม](http://localhost:8088) และตรวจ [health](http://localhost:8088/api/health) โดยปกติจะได้ `{"ok":true}` ปิดด้วย `docker compose down` การรีสตาร์ต backend ทำให้ห้องทั้งหมดหาย

- **เล่นคนเดียว** เล่น 8 รอบโดยไม่มีเวลา หรือเลือก 1–4 AI แล้วกดแข่งกับ AI
- **ออนไลน์** กรอกชื่อ สร้างห้อง แล้วส่งรหัส 6 ตัวให้เพื่อนเปิดเว็บเดียวกันจากเบราว์เซอร์ของตนและกดเข้าห้อง บน LAN ใช้ IP ของเครื่องที่รัน Compose และพอร์ตเว็บที่เข้าถึงได้จากอุปกรณ์นั้น ชื่อในห้องต้องต่างกัน ตั้งเวลาแล้วให้ทุกคนกดพร้อม เจ้าของห้องกดเริ่ม
- **การเล่น** เลือกขุดช่องขอบทอง อ่าน ⚠ และสำรวจอุโมงค์เพื่อหา ◆ ขนแร่จากรถเข้าคลัง ขายแล้วอัปเกรดเพื่อลงลึกขึ้น รอบสุดท้ายรีบขายหรืออย่างน้อยเก็บเข้าคลัง ดู [กติกาเต็ม](docs/GAME_RULES.md)
- **กลับเข้าเกม** รีโหลดแท็บเดิมเพื่อเชื่อมใหม่ด้วย sessionStorage การปิดแท็บหรือลบข้อมูลอาจทำให้เสียสิทธิ์ในที่นั่ง รหัสห้องใช้กู้ที่นั่งไม่ได้ การเชื่อมด้วยสิทธิ์เดียวกันครั้งล่าสุดแทนที่ครั้งก่อน

## Deploy อัตโนมัติจาก GitHub ไป Netlify

1. ใน Netlify เลือก **Add new project → Import an existing project → GitHub** แล้วเลือก `ottowan/gold-rush` และ production branch `main`
2. ใช้รากรีโปเป็น Base directory โดยปล่อยช่อง Base และ Package directory ว่าง ให้ Netlify อ่าน `netlify.toml` ซึ่งกำหนด `npm run build` และ publish `frontend/dist` ห้ามตั้ง base เป็น frontend เพราะต้อง build Go ด้วย
3. ใช้บัญชีที่รองรับ [Netlify Server](https://docs.netlify.com/build/server/) แล้วกด Deploy เมื่อเชื่อมสำเร็จ การ push ไป main จะเริ่ม build อัตโนมัติ ไม่ต้องใส่ GitHub Secrets โดยปกติปล่อย PUBLIC_ORIGIN ว่างเพื่อตรวจ Host ของแต่ละ deploy
4. ตรวจว่า build log ตรวจพบ Netlify Server แล้วเปิด `/api/health` บนโดเมนที่ deploy ต้องได้ `{"ok":true}` จากนั้นลองสร้างและเข้าห้องจากสองเบราว์เซอร์ ทดสอบซ้ำด้วย `npm run smoke` จาก frontend โดยกำหนด BASE_URL เป็น URL ไซต์

สคริปต์ `netlify/build.mjs` ทดสอบ Go สร้างไบนารี Linux สำหรับ x64 และ arm64 แล้วรัน lint, tests และ build ของเว็บ ไฟล์เว็บส่งผ่าน CDN ส่วน `netlify/server/index.mjs` ทำงานบน Node 24 เปิด Go บน loopback แล้วส่งต่อ /api และ /ws ภายใน instance เดียว กำหนด scale.max = 1 เพื่อให้ทุกคนใช้ห้องชุดเดียว รัน build เองได้ด้วย `npm ci` แล้ว `npm run build` ที่รากรีโป

Netlify Server ยังเป็น Early Access ต้องรองรับการรันโปรเซส Go ลูกและสิทธิ์ execute ใน /tmp ตรวจ deploy log หากเริ่มเซิร์ฟเวอร์ไม่ได้ การเชื่อมต่อ WebSocket ที่เปิดไว้ทำให้ instance ใช้เครดิตต่อเนื่อง ห้องในหน่วยความจำจะหายเมื่อเปลี่ยน instance หรือ deploy เซิร์ฟเวอร์ใหม่ ดู [ข้อจำกัดการทำงาน](https://docs.netlify.com/build/server/limits/)

## พัฒนาบนเครื่อง

ใช้ Go 1.27, Node.js 24 และ npm เปิดสองเทอร์มินัลที่รากโครงการ

```
cd backend
go run ./cmd/server
```

```
cd frontend
npm ci
npm run dev
```

เปิด URL ที่ Vite แสดง ปกติ http://localhost:5173 เส้นทาง /api และ /ws ใช้ proxy ไปพอร์ต 8080 หากเปลี่ยน PORT โดยตรงต้องปรับ vite.config.ts ด้วย

| ตัวแปร | ค่าเริ่มต้น | การใช้งาน |
| --- | --- | --- |
| WEB_PORT | 8088 | พอร์ตเว็บของ Compose |
| BOT_DELAY_MS | 550 | หน่วงต่อคำสั่งบอต 0–5000 ms, 0 ทำงานใน tick ถัดไป |
| PUBLIC_ORIGIN | ว่าง | ตรวจ Origin เทียบ Host หากกำหนดจะรับเฉพาะ origin นั้น เช่น https://mine.example.org ไม่มี / ท้าย |
| PORT | 8080 | พอร์ต Go เมื่อรันโดยตรง ภายใน Compose ใช้ 8080 |

Compose อ่าน .env ที่รากได้ตาม .env.example การรัน Go โดยตรงอ่าน environment ของ process ควรใช้ TLS reverse proxy สำหรับ HTTPS/WSS เมื่อเปิดภายนอก ตั้ง PUBLIC_ORIGIN ให้ตรง URL จริง ส่งต่อ Host และ WebSocket upgrade รวมถึงจำกัดทราฟฟิกที่ proxy ด้วย Compose นี้ให้ HTTP สำหรับทดสอบในเครือข่ายที่ไว้ใจได้

## ทดสอบ

จาก backend รัน

```
go test ./...
go vet ./...
go build ./cmd/server
go test -race ./...
```

บน Windows หากไม่มี C compiler สำหรับ race detector ใช้ PowerShell จาก backend

```powershell
docker run --rm -v "${PWD}:/src" -w /src golang:1.27-bookworm go test -race ./...
```

จาก frontend หลัง npm ci รัน

```
npm run lint
npm test
npm run build
npx playwright install chromium
npm run smoke
```

build เรียก tsc ก่อน Vite ส่วน smoke ต้องเปิด Compose ไว้ก่อน ใช้ BASE_URL เพื่อเปลี่ยน URL ทดสอบ หรือกำหนด `$env:CHANNEL='chrome'` ใน PowerShell เพื่อใช้ Chrome ที่มีอยู่แทนการติดตั้ง Chromium ทดสอบโดยเปิด browser contexts แยกกันที่ 1440 และ 390 px สร้างห้อง เล่นจนจบ รีโหลด ตรวจข้อมูลส่วนตัว และกลับล็อบบี้

## โครงสร้างและข้อตกลง

- backend/internal/game เป็น pure Go เก็บกติกาและสร้าง View ต่อที่นั่ง ปรับสมดุลที่ board.go รวมตารางราคา เครื่องมือ ความกว้าง และสัดส่วนชั้นหิน ตัวเลขกำกับใน UI และคู่มืออิงกติกา Phase 1
- backend/internal/room ใช้ Fiber v3 กับ fasthttp WebSocket, in-memory Hub และ mutex ต่อห้อง มีตัวตรวจเวลาเดียวทุก 80 ms การส่งข้อมูลไปเครือข่ายอยู่ใน writer แยก ไม่ถือ mutex ขณะส่ง บอตใน internal/bot รับเฉพาะ View และใช้ Apply เดียวกับมนุษย์
- frontend/src ใช้ React, TypeScript, Vite และ Tailwind พร้อม CSS และ SVG ต้นฉบับ ใช้ Lucide, Kanit และ Rye จาก npm ไม่มีบริการภายนอกขณะเล่น
- POST /api/rooms รับ Name, Mode (solo, ai, online), Bots ส่วน POST /api/rooms/:code/join รับ Name ทั้งคู่ตอบ Code และ Token ใช้เป็นข้อความแรกของ /ws ภายใน 5 วินาที รวมถึง reconnect ไม่ส่ง token ใน URL
- ตัวอย่างคำสั่ง `{"RequestID":"a1","ExpectedVersion":4,"Action":{"Type":"MINE","Row":1,"Col":2}}` ส่งตาม Version ล่าสุดใน snapshot ได้ RequestID กับ Error (ว่างเมื่อสำเร็จ) และ snapshot เฉพาะตน ใช้ Game เป็น null ในล็อบบี้ และ Game.Results เมื่อจบ มีขีดจำกัด 2 KiB ต่อข้อความ 20 ข้อความต่อวินาทีต่อ socket และ 100 คำขอ HTTP/upgrade ต่อนาทีต่อ IP ที่ backend เห็น ซึ่งอาจแชร์กันผ่าน proxy จำกัด 4096 รหัสคำสั่งต่อที่นั่ง
- ชื่อว่างในหน้าเว็บจะสุ่มชื่อให้ ตั้งเวลาออนไลน์ได้ 30/60/90/120 วินาที เปลี่ยนเวลาแล้วต้องพร้อมใหม่ AI ใช้ 60 วินาที Solo ไม่จับเวลา ตัดการเชื่อมต่อระหว่างเกมไม่หยุดเวลา ในล็อบบี้เก็บที่นั่งออฟไลน์ไว้ 60 วินาทีเพื่อให้รีโหลดได้ เมื่อออกเจ้าของย้ายไปที่นั่งแรกที่เหลือ
- ผู้เล่นคนแรกที่ขอเล่นใหม่หรือออกหลังจบออนไลน์จะเปิดล็อบบี้อีกครั้ง หน้าผลของคนอื่นที่ยังเชื่อมอยู่แสดงต่อจนกดเลือก ทุกคนต้องพร้อมใหม่ก่อนเริ่ม เกมใหม่สุ่ม seed ใหม่และล้างทรัพยากร
- ห้องว่างไม่มีคนถูกเก็บกวาดอัตโนมัติ อายุเมื่อไม่มีกิจกรรมในล็อบบี้ 30 นาที หลังจบ 15 นาที ระหว่างเล่น 24 ชั่วโมง รองรับ instance เดียว ไม่มีฐานข้อมูล ไม่ผ่านการตรวจความปลอดภัยหรือโหลดระดับ production
