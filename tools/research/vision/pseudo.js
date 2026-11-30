// 今の目（色で追う）で記録のコマに名前付きの枠を自動で付ける（鍛え直す材料）。使い方：node pseudo.js <フォルダ> <説明のコマ> '<me の枠 JSON>' '<opponent の枠 JSON>'
const fs = require('fs'), path = require('path'); const { PNG } = require('pngjs');
const { createEye } = require('/home/claude/claude-hands/tools/research/eye.js'); require('/home/claude/claude-hands/tools/research/games/sf2-ryu.js');
const [dir, at, a, b] = process.argv.slice(2); const B = +at;
const eye = createEye(Object.assign({}, globalThis.SF2_RYU.eye));
const files = fs.readdirSync(dir).filter(n => /^f\d+\.png$/.test(n)).sort(); const out = {};
files.forEach((n, i) => { const p = PNG.sync.read(fs.readFileSync(path.join(dir, n))); eye.step({ width: p.width, height: p.height, data: p.data });
  if (i === B) eye.brief({ actors: [{ name: 'me', box: JSON.parse(a) }, { name: 'opponent', box: JSON.parse(b) }], ignore: [[0, 40, 512, 72]] });
  if (i > B && i % 3 === 0) { const r = {}; for (const nm of ['me', 'opponent']) { const t = eye.byName(nm); if (t) r[nm] = [Math.round(t.x - t.w / 2), Math.round(t.bottom - t.h), Math.round(t.w), Math.round(t.h), Math.round((t.conf || 0) * 100)]; } out[i] = r; } });
fs.writeFileSync(path.join(dir, 'pseudo.json'), JSON.stringify(out)); console.log(dir, Object.keys(out).length, 'コマ・両方あり', Object.values(out).filter(r => r.me && r.opponent).length);
