export type Cell = {
  Kind?: number;
  Danger?: number;
  Rich?: number;
  Frontier: boolean;
};
export type Stats = { Mined: number; Hits: number; Used: number; Cash: number };
export type Result = Stats & {
  Seat: number;
  Rank: number;
  Score: number;
  StockPoints: number;
  ToolPoints: number;
};
export type Game = {
  Width: number;
  Active: number;
  Round: number;
  AP: number;
  Tools: number[];
  Cells: Cell[];
  Prices: number[];
  Costs: number[];
  Mining: number[][];
  Me: Stats & { Cart: number[]; Stock: number[]; Tool: number };
  Log: {
    Type: string;
    Seat: number;
    Kind: number;
    Lost: number;
    Row: number;
    Col: number;
  }[];
  Results: Result[] | null;
};
export type Snapshot = {
  Version: number;
  You: number;
  Mode: string;
  Code: string;
  Seconds: number;
  Remaining: number;
  Seats: { Name: string; Bot: boolean; Ready: boolean; Online: boolean }[];
  Game: Game | null;
};
export type Action = {
  Type: string;
  Row?: number;
  Col?: number;
  Amounts?: number[];
};
export type Send = (a: Action, seconds?: number) => void;
export const units = (b: number[]) => b.reduce((a, n) => a + n, 0);
export const total = (b: number[], prices: number[]) =>
  units(b.map((x, i) => x * prices[i]));
export function reason(
  c: Cell,
  survey: boolean,
  full: boolean,
  cost: number,
  ap: number,
) {
  if (!ap) return "turn";
  if (survey)
    return c.Danger === undefined || c.Rich !== undefined ? "survey" : "";
  if (full) return "fullCart";
  if (!c.Frontier) return "blocked";
  return !cost ? "depth" : cost > ap ? "ap" : "";
}
export const words: Record<string, [string, string]> = {
  solo: ["เล่นคนเดียว", "Solo Sandbox"],
  ai: ["แข่งกับ AI", "Play vs AI"],
  online: ["สร้างห้อง", "Create room"],
  join: ["เข้าห้อง", "Join room"],
  rules: ["วิธีเล่น", "How to play"],
  name: ["ชื่อนักขุด", "Miner name"],
  code: ["รหัสห้อง", "Room code"],
  copy: ["คัดลอก", "Copy"],
  copied: ["คัดลอกแล้ว", "Copied"],
  home: ["กลับหน้าหลัก", "Back home"],
  ready: ["ทุกคนต้องพร้อม (2–5 คน)", "Need 2–5 ready players"],
  READY: ["พร้อม", "Ready"],
  wait: ["รอ", "Waiting"],
  undo: ["ยกเลิกพร้อม", "Unready"],
  START: ["เริ่มเกม", "Start"],
  host: ["เจ้าของห้องเท่านั้น", "Host only"],
  leave: ["ออกจากห้อง", "Leave room"],
  REMATCH: ["เล่นอีกครั้ง", "Rematch"],
  timer: ["วินาทีต่อเทิร์น", "Seconds per turn"],
  you: ["คุณ", "You"],
  round: ["รอบ", "Round"],
  turn: ["รอเทิร์นของคุณ", "Wait for your turn"],
  your: ["เทิร์นของคุณ", "Your turn"],
  offline: ["ออฟไลน์", "Offline"],
  loading: ["กำลังเชื่อมต่อ…", "Connecting…"],
  disconnected: ["ติดต่อเซิร์ฟเวอร์ไม่ได้", "Server disconnected"],
  retry: ["กำลังเชื่อมต่อใหม่…", "Reconnecting…"],
  missing: ["ไม่พบห้อง หรือห้องหมดอายุ", "Room missing or expired"],
  full: ["ห้องเต็ม", "Room full"],
  started: ["เริ่มเกมแล้ว", "Already started"],
  session: ["เซสชันหมดอายุ", "Session expired"],
  invalid: ["ข้อมูลหรือคำสั่งไม่ถูกต้อง", "Invalid input or action"],
  limit: ["คำขอมากเกินไป", "Too many requests"],
  nameUsed: ["ชื่อนี้มีคนใช้แล้ว", "Name already taken"],
  duplicate: ["คำสั่งซ้ำ", "Duplicate request"],
  stale: ["สถานะเปลี่ยนแล้ว กรุณาลองอีกครั้ง", "State updated, try again"],
  over: ["จบเกม", "Game over"],
  timeout: ["หมดเวลา", "Timed out"],
  notice: [
    "ห้องและเกมจะหายเมื่อเซิร์ฟเวอร์รีสตาร์ต",
    "Rooms and games are lost on server restart",
  ],
  MINE: ["ขุด", "Mine"],
  SURVEY: ["สำรวจ", "Survey"],
  EXTRACT: ["ขนเข้าคลัง", "Extract"],
  SELL: ["ขายแร่", "Sell"],
  UPGRADE_PICKAXE: ["อัปเกรด", "Upgrade"],
  END_TURN: ["จบเทิร์น", "End turn"],
  cart: ["รถเข็น", "Cart"],
  stock: ["คลัง", "Warehouse"],
  emptyCart: ["รถเข็นว่าง", "Empty cart"],
  fullCart: ["รถเต็ม ต้องขนเข้าคลังก่อน", "Cart full, extract first"],
  emptyStock: ["คลังว่าง", "Empty warehouse"],
  max: ["ระดับสูงสุด", "Max level"],
  funds: ["เงินไม่พอ", "Insufficient gold"],
  depth: ["ต้องอัปเกรดเครื่องมือ", "Upgrade tool first"],
  blocked: [
    "เลือกช่องปิดติดทางเปิดใน 4 ทิศ",
    "Choose hidden tile next to open tunnel (4-way)",
  ],
  ap: ["AP ไม่พอ", "Not enough AP"],
  survey: ["เลือกทางเปิดที่ยังไม่สำรวจ", "Choose unsurveyed open tunnel"],
  danger: ["อันตราย", "Danger"],
  rich: ["แหล่งแร่ส่วนตัว", "Private richness"],
  hidden: ["ยังไม่เปิด", "Hidden"],
  empty: ["หินเปล่า", "Empty rock"],
  hazard: ["ถล่ม", "Cave-in"],
  lost: ["เสีย", "Lost"],
  log: ["เหตุการณ์ล่าสุด", "Recent activity"],
  last: ["รอบสุดท้าย! แร่บนรถไม่มีคะแนน", "Last round! Cart scores zero"],
  score: ["คะแนน", "Score"],
  cash: ["เงินสด", "Cash"],
  tool: ["อุปกรณ์", "Tool"],
  mined: ["แร่ที่ขุด", "Ores mined"],
  hits: ["ถล่ม", "Cave-ins"],
  used: ["AP ที่ใช้", "AP used"],
  all: ["ทั้งหมด", "All"],
  close: ["ปิด", "Close"],
  tools: [
    "พลั่วพื้นฐาน|พลั่วเหล็ก|สว่านเพชร",
    "Basic Pickaxe|Steel Pickaxe|Diamond Drill",
  ],
  ores: [
    "ทองแดง|เหล็ก|เงิน|ทอง|เพชร|เอเธอร์",
    "Copper|Iron|Silver|Gold|Diamond|Aether Crystal",
  ],
  layers: ["ผิวดิน|ใต้พิภพ|เหวลึก", "Surface|Deep|Abyss"],
  guide: [
    "แข่งสะสมคะแนนใน 8 รอบ ได้ 4 AP ทุกเทิร์น ผู้เริ่มรอบหมุนเวียนกัน|ขุดช่องขอบทองที่ติดอุโมงค์ใน 4 ทิศ ⚠ นับช่องถล่มรอบตัว 8 ทิศ กดสำรวจทางเปิดเพื่อดู ◆ จำนวนช่องแร่ส่วนตัว นับรวมช่องที่ขุดไปแล้ว|รถเข็นจุ 4 หน่วยและเก็บข้ามเทิร์น ถ้าเหมืองถล่มจะเสียครึ่งหนึ่งปัดลง เริ่มจากแร่แพงสุด ขนเข้าคลังก่อนขายเพื่อซื้อเครื่องมือขุดลึกขึ้น|คะแนน = เงินสด + ครึ่งมูลค่าคลัง + ครึ่งเงินที่จ่ายค่าอัปเกรด ปัดลงแยกกัน รถเข็นไม่นับ เสมอดูเงินสด แล้วครองอันดับร่วม",
    "Play 8 rounds with 4 AP each turn. The first seat rotates each round.|Mine amber tiles beside tunnels (4 directions). ⚠ counts cave-ins in the 8 surrounding tiles. Survey open tunnels for ◆ private ore counts. Both include previously mined tiles.|Carry up to 4 across turns. Cave-ins take half rounded down, most valuable first. Extract to secure ore, then sell to fund better tools.|Score = cash + half warehouse value + half upgrade spending, each rounded down. Cart scores zero. Cash breaks ties, then share rank.",
  ],
};
