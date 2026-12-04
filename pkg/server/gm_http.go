package server

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
)

// StartGMHTTP starts the embedded local GM HTTP console (default 127.0.0.1:8079)
// usable from both desktop browser and iOS WKWebView GM sheet.
func (ws *WorldServer) StartGMHTTP() string {
	addr := ws.Rules().GmHttpAddr
	if addr == "" {
		addr = "127.0.0.1:8079"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(gmHTMLPage))
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"character": ws.ActiveCharacter(),
			"rules":     ws.Rules(),
			"warps":     QuickWarps,
		})
	})
	mux.HandleFunc("/api/gm/currency", func(w http.ResponseWriter, r *http.Request) {
		g, _ := strconv.ParseInt(r.URL.Query().Get("gold"), 10, 64)
		s, _ := strconv.ParseInt(r.URL.Query().Get("silver"), 10, 64)
		c, _ := strconv.ParseInt(r.URL.Query().Get("coins"), 10, 64)
		ws.GMAddCurrency(g, s, c)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/api/gm/level", func(w http.ResponseWriter, r *http.Request) {
		lv, _ := strconv.Atoi(r.URL.Query().Get("level"))
		ws.GMSetLevel(lv)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/api/gm/exp", func(w http.ResponseWriter, r *http.Request) {
		exp, _ := strconv.ParseInt(r.URL.Query().Get("exp"), 10, 64)
		ws.GMAddExp(exp)
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/api/gm/warp", func(w http.ResponseWriter, r *http.Request) {
		mid, _ := strconv.Atoi(r.URL.Query().Get("mapId"))
		gx, _ := strconv.Atoi(r.URL.Query().Get("gx"))
		gy, _ := strconv.Atoi(r.URL.Query().Get("gy"))
		err := ws.Teleport(mid, gx, gy)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	mux.HandleFunc("/api/gm/rules", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			cur := ws.Rules()
			if err := json.NewDecoder(r.Body).Decode(&cur); err == nil {
				_ = ws.GMUpdateRules(cur)
			}
		} else {
			ws.GMReloadRules()
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(ws.Rules())
	})

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return ""
	}
	go func() {
		_ = http.Serve(ln, mux)
	}()
	return fmt.Sprintf("http://%s", ln.Addr().String())
}

const gmHTMLPage = `<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>世界OL 原生单机 GM 控制台</title>
<style>
body{font-family:-apple-system,"Microsoft YaHei",sans-serif;background:#101624;color:#eef3ff;margin:0;padding:16px}
.card{background:#182136;border:1px solid #35476e;border-radius:10px;padding:14px;margin-bottom:12px}
h2{margin:0 0 10px;font-size:16px;color:#ffd26a}
button{background:#2d5aa8;color:#fff;border:none;border-radius:6px;padding:8px 12px;margin:4px;font-size:13px;cursor:pointer}
button.gold{background:#b57c18}
input{background:#0c111d;color:#fff;border:1px solid #445a88;border-radius:5px;padding:6px 8px;width:90px}
#status{color:#7ee89a;font-size:13px;min-height:20px}
</style></head><body>
<div class="card"><h2>世界OL · 实时 GM & 二开规则面板</h2><div id="charInfo">加载中...</div><div id="status"></div></div>
<div class="card"><h2>角色数值</h2>
  <button class="gold" onclick="call('/api/gm/currency?gold=100000&silver=100000&coins=100000')">+10万全货币</button>
  <button onclick="call('/api/gm/exp?exp=50000')">+5万经验</button>
  <button onclick="call('/api/gm/level?level=30')">直达30级</button>
  <button onclick="call('/api/gm/level?level=60')">直达60级</button>
  <button onclick="call('/api/gm/level?level=97')">直达满级97</button>
</div>
<div class="card"><h2>全图瞬间传送</h2><div id="warps"></div>
  自定义地图ID: <input id="customMap" type="number" value="14"> <button onclick="call('/api/gm/warp?mapId='+document.getElementById('customMap').value)">传送</button>
</div>
<div class="card"><h2>个人二开规则 (mods/rules.json 实时生效)</h2>
  经验倍率: <input id="expM" type="number" step="0.5" value="1">
  掉率倍率: <input id="dropM" type="number" step="0.5" value="1">
  等级上限: <input id="lvCap" type="number" value="97">
  <button class="gold" onclick="saveRules()">保存并热生效</button>
</div>
<script>
async function refresh(){
  const d = await (await fetch('/api/state')).json();
  if(d.character){
    const c = d.character;
    document.getElementById('charInfo').innerText = c.name+' ['+c.race+'·'+c.job+'] Lv.'+c.level+' | 地图#'+c.mapId+' ('+c.gx+','+c.gy+') | 金:'+c.gold+' 银:'+c.silver+' 铜:'+c.coins;
  } else {
    document.getElementById('charInfo').innerText = '当前在登录/选角界面（进入游戏后即可实时修改）';
  }
  document.getElementById('expM').value = d.rules.expMultiplier;
  document.getElementById('dropM').value = d.rules.dropMultiplier;
  document.getElementById('lvCap').value = d.rules.levelCap;
  document.getElementById('warps').innerHTML = d.warps.map(w=>'<button onclick="call(\'/api/gm/warp?mapId='+w.MapID+'&gx='+w.GX+'&gy='+w.GY+'\')">'+w.Name+'</button>').join('');
}
async function call(u){ await fetch(u); document.getElementById('status').innerText='操作成功: '+u; refresh(); }
async function saveRules(){
  const r = {expMultiplier:+expM.value, dropMultiplier:+dropM.value, levelCap:+lvCap.value, scrollOneLevel:true, exchangeUnlimitedStock:true, showPerfOverlay:true};
  await fetch('/api/gm/rules',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(r)});
  document.getElementById('status').innerText='mods/rules.json 已更新并实时生效！'; refresh();
}
refresh(); setInterval(refresh, 3000);
</script></body></html>`
