

/* ==========================================================================
   1. 示例数据与软件核心交互状态（保持原有语义与行为）
   ========================================================================== */
const seedCommands = [
  {id:1,name:'当前 IP 地址',command:'ipconfig getifaddr en0',group:'状态速览',auto:true,direct:true,notify:false,hidden:false,output:'192.168.31.108'},
  {id:2,name:'查看 Git 分支',command:'git branch --show-current',group:'状态速览',auto:true,direct:false,notify:false,hidden:false,directory:'~/Developer/menu-bar-executor',output:'main'},
  {id:3,name:'启动 Docker 服务',command:'open -a Docker',group:'开发工具',auto:false,direct:true,notify:true,hidden:false,output:''},
  {id:4,name:'启动本地开发环境',command:'docker compose up -d',group:'开发工具',auto:false,direct:false,notify:true,hidden:false,directory:'~/Developer/workspace',output:'Container workspace-db  Started\nContainer workspace-app  Started'},
  {id:5,name:'清理 Xcode 缓存',command:'rm -rf ~/Library/Developer/Xcode/DerivedData/*',group:'开发工具',auto:false,direct:true,notify:true,hidden:false,output:''},
  {id:6,name:'显示隐藏文件',command:'defaults write com.apple.finder AppleShowAllFiles -bool true\nkillall Finder',group:'日常操作',auto:false,direct:true,notify:true,hidden:false,output:''},
  {id:7,name:'刷新 DNS 缓存',command:'sudo dscacheutil -flushcache',group:'日常操作',auto:false,direct:true,notify:true,hidden:false,output:'sudo: a terminal is required to read the password',failed:true},
  {id:8,name:'打开下载文件夹',command:'open ~/Downloads',group:'日常操作',auto:false,direct:true,notify:false,hidden:false,output:''}
];
const seedRecords = [
  {id:101,name:'启动本地开发环境',command:'docker compose up -d',success:true,time:'今天 10:42:08',output:'Container workspace-db  Started\nContainer workspace-app  Started'},
  {id:102,name:'刷新 DNS 缓存',command:'sudo dscacheutil -flushcache',success:false,time:'今天 10:38:51',output:'sudo: a terminal is required to read the password'},
  {id:103,name:'启动 Docker 服务',command:'open -a Docker',success:true,time:'今天 10:37:22',output:''},
  {id:104,name:'显示隐藏文件',command:'defaults write com.apple.finder AppleShowAllFiles -bool true\nkillall Finder',success:true,time:'昨天 18:06:34',output:''}
];
const seedGroupOrder = ['状态速览','开发工具','日常操作'];
const seedSettings = {launch:true,updates:true,input:'不切换',shortcut:'⌃⌥Space'};

const EYE_SVG='<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0"/><circle cx="12" cy="12" r="3"/></svg>';
const EYE_OFF_SVG='<svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.747 10.747 0 0 1-1.444 2.49"/><path d="M14.084 14.158a3 3 0 0 1-4.242-4.242"/><path d="M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143"/><path d="m2 2 20 20"/></svg>';
const PLAY_SVG='<svg width="11" height="11" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><polygon points="6 4 20 12 6 20 6 4"/></svg>';
const COPY_SVG='<svg width="12" height="12" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>';
const SUN_SVG='<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.93 4.93 1.41 1.41"/><path d="m17.66 17.66 1.41 1.41"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.34 17.66-1.41 1.41"/><path d="m19.07 4.93-1.41 1.41"/></svg>';
const MOON_SVG='<svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/></svg>';

const PINYIN_MAP={当:'dang',前:'qian',地:'di',址:'zhi',查:'cha',看:'kan',分:'fen',支:'zhi',启:'qi',动:'dong',服:'fu',务:'wu',本:'ben',开:'kai',发:'fa',环:'huan',境:'jing',清:'qing',理:'li',缓:'huan',存:'cun',显:'xian',示:'shi',隐:'yin',藏:'cang',文:'wen',件:'jian',刷:'shua',新:'xin',打:'da',下:'xia',载:'zai',夹:'jia',副:'fu'};

let commands=structuredClone(seedCommands),groupOrder=[...seedGroupOrder],hiddenGroups=new Set(),hideUngrouped=false;
let records=structuredClone(seedRecords);
let settings={...seedSettings};

let query='',historyQuery='',selected=0,selectedRecord=101,onlyFailed=false,autoState='success';
let selectedGroup='开发工具',renamingGroup=null,creatingGroup=false,pendingDissolveGroup=null,dragType=null,dragPayload=null;
let editorId=null,editorOrigin=null,returnFocus=null,popoverFocus=null;

/* ==========================================================================
   2. 对外产品导览文案（面向真实 macOS 用户，无内部研发术语）
   ========================================================================== */
/* ==========================================================================
   3. 工具函数与软件界面渲染逻辑（窗口内部 DOM 与行为保持原样）
   ========================================================================== */
const $=s=>document.querySelector(s);
const escapeHTML=value=>String(value??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const traffic='<div class="traffic" aria-hidden="true"><i></i><i></i><i></i></div>';
const isGroupHidden=g=>(!g||g==='__UNGROUPED__')?hideUngrouped:hiddenGroups.has(g);
const isCommandEffectiveHidden=c=>!!c.hidden||isGroupHidden(c.group||'__UNGROUPED__');
const managedGroups=()=>{const seen=new Set(),ordered=[];for(const g of groupOrder){if(g&&!seen.has(g)){seen.add(g);ordered.push(g)}}for(const c of commands){if(c.group&&!seen.has(c.group)){seen.add(c.group);ordered.push(c.group)}}return ordered};
const pruneHiddenGroups=()=>{const valid=new Set(managedGroups());for(const g of [...hiddenGroups]){if(!valid.has(g))hiddenGroups.delete(g)}};
const groupKeys=()=>{const appeared=[...new Set(commands.map(c=>c.group||''))];if(!groupOrder.length)return appeared;const named=appeared.filter(g=>g!==''),ordered=groupOrder.filter(g=>named.includes(g)),remaining=named.filter(g=>!ordered.includes(g));return appeared.includes('')?[...ordered,...remaining,'']:[...ordered,...remaining]};

function matchNameIndices(text,rawQuery){const trimmed=rawQuery.trim();if(!trimmed)return [];const low=text.toLocaleLowerCase(),qLow=trimmed.toLocaleLowerCase(),idx=low.indexOf(qLow);if(idx>=0)return Array.from({length:trimmed.length},(_,k)=>idx+k);const q=qLow.replace(/\s+/g,'');if(!q)return null;const chars=[...text],tokens=chars.map(ch=>({low:ch.toLocaleLowerCase(),py:PINYIN_MAP[ch]||''}));const memo=new Map();const solve=(i,j,mode)=>{if(j===q.length)return {score:0,ids:[]};if(i===tokens.length)return null;const key=i+','+j+','+mode;if(memo.has(key))return memo.get(key);let best=null;const t=tokens[i],opts=[];if(q[j]===t.low)opts.push([1,true]);if(t.py){let k=0;while(k<t.py.length&&j+k<q.length&&q[j+k]===t.py[k])k++;for(let l=k;l>=1;l--)if(!opts.some(o=>o[0]===l))opts.push([l,false])}for(const[len,lit]of opts){const rest=solve(i+1,j+len,1);if(!rest)continue;const s=rest.score+10+(lit?12:0)+(mode===1?28:0)+(t.py&&len===t.py.length?6:0);const cand={score:s,ids:[i,...rest.ids]};if(!best||cand.score>best.score)best=cand}const skip=solve(i+1,j,mode===0?0:2);if(skip){const cand={score:skip.score-(mode===0?0:4),ids:skip.ids};if(!best||cand.score>best.score)best=cand}memo.set(key,best);return best};const res=solve(0,0,0);return res?res.ids:null}
function matchesName(text,rawQuery){return matchNameIndices(text,rawQuery)!==null}
function highlightName(text,rawQuery){const ids=matchNameIndices(text,rawQuery);if(!ids||!ids.length)return escapeHTML(text);const set=new Set(ids),chars=[...text];let out='',inMark=false;for(let i=0;i<chars.length;i++){const m=set.has(i);if(m&&!inMark){out+='<mark class="hl">';inMark=true}else if(!m&&inMark){out+='</mark>';inMark=false}out+=escapeHTML(chars[i])}return inMark?out+'</mark>':out}
function filtered(){return groupKeys().flatMap(group=>commands.filter(c=>(c.group||'')===group&&matchesName(c.name,query)))}
function visibleFiltered(){return filtered().filter(c=>!isCommandEffectiveHidden(c))}
function toast(message){$('#toast').textContent=message;$('#toast').classList.add('visible');clearTimeout(toast.timer);toast.timer=setTimeout(()=>$('#toast').classList.remove('visible'),2600)}
function markDirty(){$('#reset-demo')?.classList.add('is-dirty')}
function searchbox(value,id){return `<div class="searchbox"><span class="search-symbol" aria-hidden="true"></span><input id="${id}" placeholder="搜索命令名称" aria-label="搜索命令名称" value="${escapeHTML(value)}">${value?'<button class="clear" data-action="clearSearch" aria-label="清空搜索">×</button>':''}</div>`}
function windowbar(title,tabs=false,activeTab=''){return `<header class="windowbar">${traffic}<span class="windowtitle">${title}</span>${tabs?`<div class="windowtabs" aria-label="设置标签"><button data-navto="commands" class="${activeTab==='commands'?'active':''}">命令</button><button data-navto="settings" class="${activeTab==='general'?'active':''}">通用</button></div>`:''}</header>`}
function empty(title,detail,action,label){return `<div class="empty"><div class="empty-icon" aria-hidden="true">›_</div><strong>${escapeHTML(title)}</strong><p>${escapeHTML(detail)}</p><button data-action="${escapeHTML(action)}">${escapeHTML(label)}</button></div>`}

function palette(){
  const visibleAll=commands.filter(c=>!isCommandEffectiveHidden(c));
  const list=visibleFiltered();selected=Math.max(0,Math.min(selected,list.length-1));
  let previousGroup=null;
  const rows=list.map((c,index)=>{const group=c.group||'未分组';let heading=previousGroup!==group?`<div class="group-label">${escapeHTML(group)}</div>`:'';previousGroup=group;
  const output=autoState==='loading'?'正在执行…':autoState==='failed'?'执行失败':autoState==='empty'?'无输出':(c.output||'无输出');
  const canView=c.auto&&autoState!=='loading'&&autoState!=='empty'&&(autoState==='failed'||!!c.output);
  return heading+`<div class="palette-row ${selected===index?'selected':''}" data-index="${index}"><button class="execute" data-execute="${c.id}" title="${escapeHTML(c.name)}">${highlightName(c.name,query)}</button>${c.auto?`<${canView?'button':'div'} class="result" ${canView?`data-result="${c.id}" aria-label="查看${escapeHTML(c.name)}的结果" title="查看结果"`:''}><i class="dot ${autoState==='failed'?'failed':autoState==='loading'?'loading':''}"></i><span>${escapeHTML(output)}</span></${canView?'button':'div'}>`:''}${index<9?`<kbd>⌘${index+1}</kbd>`:''}</div>`}).join('');
  const emptyView=!commands.length?empty('还没有命令','添加一条常用命令，随时呼出执行。','add','添加命令'):(!query&&!visibleAll.length?empty('所有命令均已隐藏','可在设置中重新显示分组或命令，隐藏的自动执行命令不会运行。','openSettings','打开设置'):empty('没有匹配的命令','试试其他名称，或清空搜索。','clearSearch','清空搜索'));
  return `<div class="window palette" data-screen-label="命令面板"><div class="palette-search"><span class="search-symbol" aria-hidden="true"></span><input id="palette-search" aria-label="搜索命令名称" placeholder="搜索命令名称" autocomplete="off" value="${escapeHTML(query)}">${query?'<button class="clear" data-action="clearSearch" aria-label="清空搜索">×</button>':'<kbd>esc</kbd>'}</div><div class="palette-list">${rows||emptyView}</div><footer class="windowfoot"><div class="palette-help"><kbd>↑</kbd><kbd>↓</kbd><span>选择</span><kbd>↵</kbd><span>执行</span>${list.length?'<span class="wide-only" style="display:inline-flex;align-items:center;gap:4px"><kbd>⌘E</kbd><span>编辑</span></span>':''}</div><div class="row"><button data-navto="history">执行历史</button><button data-navto="commands">设置 <span class="muted">⌘,</span></button></div></footer></div>`;
}

function commandLibrary(){
  const named=managedGroups();
  if(selectedGroup!=='__UNGROUPED__'&&!named.includes(selectedGroup))selectedGroup=named.find(g=>commands.some(c=>c.group===g))||(commands.some(c=>!c.group)?'__UNGROUPED__':(named[0]||'__UNGROUPED__'));
  const q=query.trim().toLocaleLowerCase();
  const ungroupedCount=commands.filter(c=>!c.group).length;
  const visibleCount=commands.filter(c=>!isCommandEffectiveHidden(c)).length;
  const activeAuto=commands.filter(c=>c.auto&&!isCommandEffectiveHidden(c)).length;
  const totalAuto=commands.filter(c=>c.auto).length;
  const groupNavItem=({key,label,count,active,hidden,draggable,muted})=>{
    const a11y=hidden?`${label}，已隐藏，${count} 条命令`:`${label}，${count} 条命令`;
    const attrs=draggable?`draggable="true" data-group="${escapeHTML(key)}"`:`data-drop-group="${escapeHTML(key)}"`;
    const grip=draggable?`<span class="grip" title="拖动调整分组顺序" aria-hidden="true">⋮⋮</span>`:`<span class="grip" aria-hidden="true"></span>`;
    return `<div class="group-nav-item ${active?'active':''} ${hidden?'is-hidden':''}" role="button" tabindex="0" aria-current="${active?'true':'false'}" aria-label="${escapeHTML(a11y)}" ${attrs} data-select-group="${escapeHTML(key)}">${grip}<span class="group-nav-name${muted?' muted':''}" title="${escapeHTML(label)}">${escapeHTML(label)}</span>${hidden?`<span class="nav-hidden-eye" title="${escapeHTML(label)}已隐藏" aria-hidden="true">${EYE_OFF_SVG}</span>`:''}<span class="group-nav-count" aria-hidden="true">${count}</span></div>`;
  };
  const sideGroups=named.map(g=>{
    const active=!q&&selectedGroup===g,cnt=commands.filter(c=>c.group===g).length,hidden=hiddenGroups.has(g);
    if(renamingGroup===g)return `<div class="group-nav-item ${active?'active':''}"><span class="grip">⋮⋮</span><input class="rename-inline" id="group-rename-input" value="${escapeHTML(g)}" data-old="${escapeHTML(g)}" aria-label="重命名分组"></div>`;
    return groupNavItem({key:g,label:g,count:cnt,active,hidden,draggable:true,muted:false});
  }).join('');
  const createInput=creatingGroup?`<div class="group-nav-item"><span class="grip">⋮⋮</span><input class="rename-inline" id="new-group-input" placeholder="输入新分组名称" aria-label="新分组名称"></div>`:'';
  const ungroupedActive=!q&&selectedGroup==='__UNGROUPED__';
  const ungroupedItem=groupNavItem({key:'__UNGROUPED__',label:'未分组',count:ungroupedCount,active:ungroupedActive,hidden:hideUngrouped,draggable:false,muted:true});
  const sidebar=`<aside class="group-sidebar" aria-label="分组列表"><div class="group-sidebar-scroll"><div class="sidebar-section"><span>分组</span><span class="sidebar-hint">拖动排序</span></div>${sideGroups}${createInput}<div class="sidebar-section"><span>默认</span><span class="sidebar-hint">固定末尾</span></div>${ungroupedItem}</div><div class="group-sidebar-foot"><button class="add-group-btn" type="button" data-action="createGroup">＋ 新建分组</button></div></aside>`;
  const cmdRow=(c,allowDrag)=>{
    const grpHidden=isGroupHidden(c.group||'__UNGROUPED__');
    const autoTag=c.auto?(c.hidden?'<span class="tag paused">自动执行 · 已暂停</span>':grpHidden?'<span class="tag paused">自动执行 · 随组暂停</span>':'<span class="tag">自动执行</span>'):'';
    const hiddenTag=c.hidden?'<span class="tag hidden-badge">已隐藏</span>':'';
    const cls=c.hidden?'cmd-hidden':(grpHidden?'inherited-hidden':'');
    const eyeLabel=c.hidden?`恢复显示「${c.name}」`:`在命令面板中隐藏「${c.name}」`;
    return `<div class="command-row ${cls}" draggable="${allowDrag?'true':'false'}" data-cmd-id="${c.id}"><span class="cmd-grip" title="${allowDrag?'拖动排序或拖到左侧分组':''}">${allowDrag?'⋮⋮':''}</span><div class="grow"><h3>${q?highlightName(c.name,query):escapeHTML(c.name)} ${autoTag} ${hiddenTag}</h3><p>${escapeHTML(c.command)}</p></div><div class="row"><button class="row-icon-btn" type="button" data-dryrun="${c.id}" aria-label="试跑「${escapeHTML(c.name)}」" title="试跑此命令（不计入历史）">${PLAY_SVG}</button><button class="row-icon-btn" type="button" data-duplicate="${c.id}" aria-label="复制「${escapeHTML(c.name)}」副本" title="复制命令副本">${COPY_SVG}</button><button class="eye-row-btn ${c.hidden?'is-hidden-state':''}" type="button" data-toggle-cmd="${c.id}" aria-label="${escapeHTML(eyeLabel)}" title="${escapeHTML(eyeLabel)}">${c.hidden?EYE_OFF_SVG:EYE_SVG}</button><button data-edit="${c.id}">编辑</button></div></div>`;
  };
  let subbar='',banner='',body='';
  if(q){
    const list=filtered();
    subbar=`<div class="subbar"><div class="subbar-title">搜索结果 <small>跨全部分组 · ${list.length} 条</small></div><button type="button" data-action="clearSearch">返回当前分组</button></div>`;
    body=list.length?groupKeys().map(group=>{const items=list.filter(c=>(c.group||'')===group);const gHidden=isGroupHidden(group||'__UNGROUPED__');return items.length?`<div class="manage-group">${escapeHTML(group||'未分组')}${gHidden?'<span class="tag hidden-badge">分组已隐藏</span>':''}</div>`+items.map(c=>cmdRow(c,false)).join(''):''}).join(''):empty('没有匹配的命令','试试其他名称，或清空搜索。','clearSearch','清空搜索');
  }else{
    const target=selectedGroup==='__UNGROUPED__'?'':selectedGroup,title=target||'未分组';
    const items=commands.filter(c=>(c.group||'')===target);
    const grpHidden=isGroupHidden(selectedGroup);
    const hiddenInGrp=items.filter(c=>c.hidden).length;
    const subbarActions=`${grpHidden?'':`<button type="button" data-toggle-group="${escapeHTML(selectedGroup)}">隐藏分组</button>`}${target?`<button type="button" data-rename-group="${escapeHTML(target)}">重命名分组</button><button type="button" class="danger" data-dissolve-group="${escapeHTML(target)}">删除分组</button>`:''}`;
    subbar=`<div class="subbar"><div class="subbar-title">${escapeHTML(title)} <small>${items.length} 条${grpHidden?' · 分组已隐藏':(hiddenInGrp?` · ${hiddenInGrp} 条隐藏`:'')}</small></div>${subbarActions?`<div class="row" style="gap:4px">${subbarActions}</div>`:''}</div>`;
    if(grpHidden)banner=`<div class="group-hidden-banner"><div class="banner-left">${EYE_OFF_SVG}<span>此分组已隐藏：组内命令不会在命令面板显示，自动执行已暂停（保留单条显隐设置）。</span></div><button type="button" data-toggle-group="${escapeHTML(selectedGroup)}">恢复显示分组</button></div>`;
    body=items.length?items.map(c=>cmdRow(c,true)).join(''):empty(`「${title}」还没有命令`,'可直接从其他分组拖入命令，或点击右上角添加命令。','add','添加命令');
  }
  return `<section class="window" data-screen-label="命令管理">${windowbar('设置',true,'commands')}<div class="commands-workspace">${sidebar}<div class="commands-main"><div class="toolbar"><div class="searchbox"><span class="search-symbol" aria-hidden="true"></span><input id="command-search" placeholder="搜索全部命令名称" aria-label="搜索全部命令名称" value="${escapeHTML(query)}">${query?'<button class="clear" data-action="clearSearch" aria-label="清空搜索">×</button>':''}</div><button class="primary" data-action="add">＋ 添加命令</button></div>${subbar}${banner}<div class="commands-scroll">${body}</div></div></div><footer class="windowfoot"><span>${q?'':'拖动命令可组内排序，拖到左侧分组可跨组移动'}</span><span>共 ${commands.length} 条 · 可见 ${visibleCount} 条 · 自动执行 ${activeAuto}/${totalAuto} 生效</span></footer></section>`;
}

function toggle(key,label){return `<button class="switch" role="switch" aria-label="${label}" aria-checked="${settings[key]}" data-toggle="${key}"></button>`}
function general(){return `<section class="window" data-screen-label="通用设置">${windowbar('设置',true,'general')}<div class="settings-body"><section class="settings-section"><h3>呼出与输入</h3><div class="settings-box"><div class="setting"><div><span>全局快捷键</span><p>在任何应用中打开或关闭命令面板。</p></div><div class="row"><button data-action="shortcut" class="mono">${escapeHTML(settings.shortcut||'录制快捷键…')}</button><button class="quiet" data-action="clearShortcut" ${settings.shortcut?'':'disabled'}>清除</button></div></div><div class="setting"><div><span>面板输入法</span><p>打开时切换，关闭后恢复原输入法。</p></div><select id="input-source" aria-label="面板输入法"><option>不切换</option><option>ABC</option><option>简体拼音</option></select></div></div></section><section class="settings-section"><h3>启动、通知与更新</h3><div class="settings-box"><div class="setting"><span>登录时启动</span>${toggle('launch','登录时启动')}</div><div class="setting"><div><span>系统通知</span><p>每条命令可单独设置完成通知。</p></div><button data-action="notification">打开系统设置 ↗</button></div><div class="setting"><div><span>自动检查更新</span><p>启动时检查新版本，有更新时提醒。</p></div>${toggle('updates','自动检查更新')}</div></div></section><section class="settings-section"><h3>配置文件</h3><div class="settings-box"><div class="setting"><div><span>备份与恢复</span><p>导入会替换命令、分组和通用设置。</p></div><div class="row"><button data-action="export">导出</button><button data-action="import">导入…</button></div></div><div class="path-row"><span class="path">~/.config/menu-bar-executor/settings.json</span><button class="quiet" data-action="revealConfig">在 Finder 中显示</button></div></div></section></div><footer class="windowfoot"><span>MenuBarExecutor</span><span>命令执行超时：30 秒</span></footer></section>`}
function history(){const list=records.filter(r=>(!onlyFailed||!r.success)&&matchesName(r.name,historyQuery));const record=list.find(r=>r.id===selectedRecord)||list[0];return `<section class="window" data-screen-label="执行历史">${windowbar('执行历史')}<div class="toolbar">${searchbox(historyQuery,'history-search')}<label class="row small"><input type="checkbox" id="only-failed" ${onlyFailed?'checked':''}>仅失败</label><button data-action="clearHistory" ${records.length?'':'disabled'}>清空历史</button></div>${record?`<div class="history-body"><div class="history-list">${list.map(r=>`<button class="history-item ${r.id===record.id?'active':''}" data-record="${r.id}"><strong><i class="dot ${r.success?'':'failed'}"></i><span class="name">${historyQuery?highlightName(r.name,historyQuery):escapeHTML(r.name)}</span>${r.success?'':'<span class="fail">失败</span>'}</strong><time>${escapeHTML(r.time)}</time></button>`).join('')}</div><article class="history-detail"><div class="row spread" style="align-items:flex-start"><div><h2>${escapeHTML(record.name)}</h2><div class="meta"><span class="${record.success?'success':'danger'}">${record.success?'执行成功':'执行失败'}</span><time>${escapeHTML(record.time)}</time></div></div><button data-rerun-record="${record.id}">↻ 重新执行</button></div><div class="row spread detail-label"><h3 style="font-size:12px;font-weight:500">执行内容</h3><button class="quiet" data-copy-cmd="${record.id}" ${record.command?'':'disabled'}>复制命令</button></div><pre class="history-cmd-box">${escapeHTML(record.command)}</pre><div class="row spread detail-label"><h3 style="font-size:12px;font-weight:500">输出结果</h3><button class="quiet" data-copy-record="${record.id}" ${record.output?'':'disabled'}>复制输出</button></div><pre class="output">${escapeHTML(record.output||'（无输出）')}</pre><p class="small">每条记录最多保存 500 字符输出。</p></article></div>`:`<div class="history-empty">${empty(records.length?'没有匹配的记录':'暂无执行记录',records.length?'尝试其他名称，或清除筛选。':'手动执行命令后，记录会显示在这里。',records.length?'resetHistory':'reopen',records.length?'清除筛选':'打开命令面板')}</div>`}<footer class="windowfoot"><span>${list.length} 条记录</span><span>最近 100 条 · 不含自动执行</span></footer></section>`}
function editorPauseMessage(auto,hidden,groupName){const g=groupName.trim(),gHidden=isGroupHidden(g||'__UNGROUPED__');if(!auto||(!hidden&&!gHidden))return '';if(hidden&&gHidden)return `当前命令及所属${g?`分组「${g}」`:'未分组'}均已隐藏，恢复显示后才会自动执行。`;if(hidden)return '当前命令已设为隐藏，恢复显示后才会自动执行。';return `所属${g?`分组「${g}」`:'未分组'}当前已隐藏，恢复显示后才会自动执行。`}
function editorHintMarkup(msg){return msg?`<div class="hint-box"><strong>自动执行暂不生效：</strong>${escapeHTML(msg)}</div>`:'<p class="small">命令超过 30 秒会终止。</p>'}
function updateEditorHint(){const f=$('#editor-form'),box=$('#editor-pause-hint');if(!f||!box)return;box.innerHTML=editorHintMarkup(editorPauseMessage(f.elements.auto.checked,f.elements.hidden.checked,f.elements.group.value))}
function editorMarkup(c,inline=false){const msg=editorPauseMessage(!!c.auto,!!c.hidden,c.group||'');return `<form class="sheet ${inline?'inline':''}" id="editor-form" aria-label="${c.id?'编辑命令':'添加命令'}"><header class="sheet-head"><h2>${c.id?'编辑命令':'添加命令'}</h2><p>名称用于搜索，命令内容交给 zsh 执行。</p></header><div class="form-body"><label class="field">命令名称<input name="name" value="${escapeHTML(c.name)}" placeholder="例如：启动 Docker 服务" required></label><label class="field">命令内容<textarea name="command" spellcheck="false" required>${escapeHTML(c.command)}</textarea></label><div class="field-pair"><label class="field"><span>分组 <span class="muted">（可选）</span></span><div class="combobox"><input name="group" autocomplete="off" role="combobox" aria-autocomplete="list" aria-expanded="false" placeholder="选择或输入分组" value="${escapeHTML(c.group)}"><button type="button" class="combo-toggle" data-action="toggleGroupMenu" aria-label="展开分组列表" tabindex="-1">▾</button></div></label><label class="field"><span>工作目录 <span class="muted">（可选）</span></span><div class="row"><input class="grow" name="directory" placeholder="默认工作目录" value="${escapeHTML(c.directory)}"><button type="button" data-action="directory">选择…</button></div><span class="small">支持 ~，留空使用默认目录。</span></label></div><div class="form-divider"></div><label class="option"><input name="auto" type="checkbox" ${c.auto?'checked':''}><span>打开面板时自动执行<small>每次打开都会运行；结果显示在行内，不计入历史、不通知。</small></span></label><label class="option"><input name="direct" type="checkbox" ${c.direct?'checked':''}><span>直接执行<small>跳过 ~/.zshrc；其中的 alias、函数和环境变量不可用。</small></span></label><label class="option"><input name="notify" type="checkbox" ${c.notify?'checked':''}><span>手动执行完成后通知</span></label><label class="option"><input name="hidden" type="checkbox" ${c.hidden?'checked':''}><span>在命令面板中隐藏<small>隐藏后不出现在命令面板和搜索中，自动执行也会暂停。</small></span></label><div id="editor-pause-hint">${editorHintMarkup(msg)}</div></div><footer class="form-foot"><button type="button" data-action="cancelEditor">取消</button><button type="button" class="quiet" data-action="dryRunDraft">▶ 试跑</button>${c.id?'<button type="button" class="quiet danger" data-action="delete">删除命令…</button>':''}<button type="submit" class="primary">保存命令</button></footer></form>`}

/* ==========================================================================
   4. 对外展示外壳渲染（菜单栏情境、底部快捷体验条、产品导览）
   ========================================================================== */
function restoreSeedData(silent=false){
  commands=structuredClone(seedCommands);
  groupOrder=[...seedGroupOrder];
  hiddenGroups=new Set();
  hideUngrouped=false;
  records=structuredClone(seedRecords);
  settings={...seedSettings};
  query='';historyQuery='';selected=0;selectedRecord=101;onlyFailed=false;autoState='success';
  selectedGroup='开发工具';renamingGroup=null;creatingGroup=false;pendingDissolveGroup=null;editorId=null;
  $('#reset-demo')?.classList.remove('is-dirty');
  if(!silent)toast('已恢复初始示例数据');
}

function runTryAction(act){
  if(act==='pinyinPalette'){
    query='qd';selected=0;render('palette-search');
  }else if(act==='openResult'){
    autoState='success';query='';hiddenGroups.delete('状态速览');
    const firstAuto=commands.find(c=>c.auto);if(firstAuto)firstAuto.hidden=false;
    render();
    requestAnimationFrame(()=>{const btn=$('[data-result]');if(btn)showResult(Number(btn.dataset.result),btn)});
  }else if(act==='quickEdit'){
    const list=visibleFiltered();
    if(list[selected])openEditor(list[selected].id);
  }else if(act==='searchCmds'){
    query='docker';render('command-search');
  }else if(act==='dryRunFirst'){
    query='';render();
    requestAnimationFrame(()=>{const btn=$('[data-dryrun]');if(btn){const c=commands.find(x=>x.id===Number(btn.dataset.dryrun));if(c)showDryRun(c,btn)}});
  }else if(act==='demoHiddenGroup'){
    query='';hiddenGroups.add('状态速览');selectedGroup='状态速览';markDirty();render();
  }else if(act==='addCmd'){
    openEditor();
  }else if(act==='editExisting'){
    editorId=commands[2]?.id??null;render();
  }else if(act==='editNew'){
    editorId=-1;render();
  }else if(act==='openCombo'){
    requestAnimationFrame(()=>{const box=$('#editor-form .combobox');if(box){box.querySelector('input')?.focus();showGroupMenu(box,'')}});
  }else if(act==='dryRunDraft'){
    const btn=$('#editor-form [data-action="dryRunDraft"]');
    if(btn&&!btn.disabled)btn.click();
    else toast('请先输入命令内容后再试跑');
  }else if(act==='toggleFailedHistory'){
    onlyFailed=!onlyFailed;if(onlyFailed)selectedRecord=102;render();
  }else if(act==='pinyinHistory'){
    onlyFailed=false;historyQuery='sx';render('history-search');
  }else if(act==='rerunHistory'){
    if(!records.length)restoreSeedData(true);
    render();
    requestAnimationFrame(()=>{$('[data-rerun-record]')?.click()});
  }
}

/* ==========================================================================
   5. 命令管理拖拽、窗口交互与事件绑定（保持原有软件交互）
   ========================================================================== */
function bindCommandLibraryInteractions(){
  const ri=$('#group-rename-input');
  if(ri){ri.focus();ri.select();const commit=()=>{const next=ri.value.trim(),old=ri.dataset.old;renamingGroup=null;if(next&&next!==old){if(managedGroups().includes(next))toast(`分组「${next}」已存在`);else{groupOrder=managedGroups().map(x=>x===old?next:x);if(hiddenGroups.has(old)){hiddenGroups.delete(old);hiddenGroups.add(next)}commands.forEach(c=>{if(c.group===old)c.group=next});if(selectedGroup===old)selectedGroup=next;markDirty();toast(`已重命名为「${next}」`)}}render()};ri.onkeydown=e=>{if(e.isComposing||e.keyCode===229)return;if(e.key==='Enter')commit();if(e.key==='Escape'){renamingGroup=null;render()}};ri.onblur=commit}
  const ni=$('#new-group-input');
  if(ni){ni.focus();const commitNew=()=>{const name=ni.value.trim();creatingGroup=false;if(name){if(managedGroups().includes(name))toast(`分组「${name}」已存在`);else{groupOrder=[...managedGroups(),name];hiddenGroups.delete(name);selectedGroup=name;markDirty();toast(`已新建分组「${name}」`)}}render()};ni.onkeydown=e=>{if(e.isComposing||e.keyCode===229)return;if(e.key==='Enter')commitNew();if(e.key==='Escape'){creatingGroup=false;render()}};ni.onblur=commitNew}
  const clearHL=()=>document.querySelectorAll('.drag-over,.drag-over-after,.drag-over-reorder,.drag-over-reorder-after,.drag-over-receive').forEach(x=>x.classList.remove('drag-over','drag-over-after','drag-over-reorder','drag-over-reorder-after','drag-over-receive'));
  const clearDrag=()=>{dragType=null;dragPayload=null;document.querySelectorAll('.dragging').forEach(x=>x.classList.remove('dragging'));clearHL()};
  document.querySelectorAll('.group-nav-item[data-group],.group-nav-item[data-drop-group]').forEach(el=>{
    const key=el.dataset.group||'__UNGROUPED__';
    if(el.dataset.group){el.addEventListener('dragstart',e=>{dragType='group';dragPayload=el.dataset.group;el.classList.add('dragging');e.dataTransfer.effectAllowed='move'});el.addEventListener('dragend',clearDrag)}
    el.addEventListener('dragover',e=>{
      if(dragType==='group'&&el.dataset.group&&dragPayload!==el.dataset.group){e.preventDefault();clearHL();const order=managedGroups();el.classList.add(order.indexOf(dragPayload)<order.indexOf(el.dataset.group)?'drag-over-reorder-after':'drag-over-reorder')}
      else if(dragType==='command'){const cmd=commands.find(c=>c.id===dragPayload),tg=key==='__UNGROUPED__'?'':key;if(cmd&&(cmd.group||'')!==tg){e.preventDefault();clearHL();el.classList.add('drag-over-receive')}}
    });
    el.addEventListener('dragleave',()=>el.classList.remove('drag-over-reorder','drag-over-reorder-after','drag-over-receive'));
    el.addEventListener('drop',e=>{
      e.preventDefault();
      if(dragType==='group'&&el.dataset.group&&dragPayload!==el.dataset.group){const order=managedGroups(),from=order.indexOf(dragPayload),to=order.indexOf(el.dataset.group);const[m]=order.splice(from,1);order.splice(to,0,m);groupOrder=order;markDirty();toast(`已调整分组「${m}」顺序`)}
      else if(dragType==='command'){const idx=commands.findIndex(c=>c.id===dragPayload),tg=key==='__UNGROUPED__'?'':key;if(idx>=0&&(commands[idx].group||'')!==tg){const[moved]=commands.splice(idx,1);moved.group=tg;commands.push(moved);pruneHiddenGroups();markDirty();toast(`已将「${moved.name}」移至${tg?`「${tg}」`:'未分组'}`)}}
      clearDrag();render();
    });
  });
  document.querySelectorAll('.command-row[draggable="true"]').forEach(row=>{
    const id=Number(row.dataset.cmdId);
    row.addEventListener('dragstart',e=>{dragType='command';dragPayload=id;row.classList.add('dragging');e.dataTransfer.effectAllowed='move'});
    row.addEventListener('dragend',clearDrag);
    row.addEventListener('dragover',e=>{if(dragType!=='command'||dragPayload===id)return;e.preventDefault();clearHL();const from=commands.findIndex(c=>c.id===dragPayload),to=commands.findIndex(c=>c.id===id);row.classList.add(from<to?'drag-over-after':'drag-over')});
    row.addEventListener('dragleave',()=>row.classList.remove('drag-over','drag-over-after'));
    row.addEventListener('drop',e=>{
      e.preventDefault();if(dragType!=='command'||dragPayload===id)return;
      const from=commands.findIndex(c=>c.id===dragPayload),to=commands.findIndex(c=>c.id===id);
      if(from>=0&&to>=0){const[m]=commands.splice(from,1);commands.splice(to,0,m);markDirty();toast(`已调整「${m.name}」顺序`)}
      clearDrag();render();
    });
  });
}

function paintSelection(scroll){
  document.querySelectorAll('#win-palette .palette-row').forEach(r=>r.classList.toggle('selected',Number(r.dataset.index)===selected));
  if(scroll)$('.palette-row.selected')?.scrollIntoView({block:'nearest'});
}
function renderDemoState(){
  document.querySelectorAll('[data-pub-autostate]').forEach(b=>{
    const on=b.dataset.pubAutostate===autoState;
    b.classList.toggle('active',on);
    b.setAttribute('aria-pressed',on?'true':'false');
  });
}
function editorCommand(){
  let c;
  if(editorId===-1){c={name:'',command:'',group:'',directory:'',notify:true}}
  else{c=commands.find(x=>x.id===editorId)||commands[2]||{name:'',command:'',notify:true};editorId=c.id??null}
  return c;
}

function render(focusId){
  const selection=focusId?$("#"+focusId)?.selectionStart:null;
  $('#win-palette').innerHTML=palette();
  $('#win-commands').innerHTML=commandLibrary();
  $('#win-general').innerHTML=general();
  $('#win-history').innerHTML=history();
  $('#win-editor').innerHTML=`<div class="window editor-window" data-screen-label="命令编辑">${editorMarkup(editorCommand(),true)}</div>`;
  if($('#input-source'))$('#input-source').value=settings.input;
  validateEditor();
  bindCommandLibraryInteractions();
  updateActiveSection();
  renderDemoState();
  renderMenubar();
  if(focusId&&$('#'+focusId)){$('#'+focusId).focus();if(selection!==null)$('#'+focusId).setSelectionRange(selection,selection)}
}

let activeSection='panel';
function scrollToSection(name){
  const map={palette:'panel',commands:'commands',general:'settings',history:'history',editor:'editor'};
  const target=document.getElementById(map[name]||name);
  if(target)target.scrollIntoView({behavior:'smooth',block:'start'});
}
function updateActiveSection(){
  document.querySelectorAll('[data-nav]').forEach(a=>a.classList.toggle('active',a.dataset.nav===activeSection));
}
function renderMenubar(){
  const now=new Date().toLocaleTimeString('zh-CN',{hour:'2-digit',minute:'2-digit',hour12:false});
  const clock=document.getElementById('mb-clock');
  if(clock)clock.textContent=now;
  const shortcut=document.getElementById('mb-shortcut');
  if(shortcut)shortcut.textContent=settings.shortcut||'未设快捷键';
}
function initSectionObserver(){
  const sections=[...document.querySelectorAll('[data-nav]')].map(a=>document.getElementById(a.dataset.nav)).filter(Boolean);
  const onScroll=()=>{
    const line=Math.min(260,innerHeight*0.32);
    let current=sections[0];
    for(const s of sections){if(s.getBoundingClientRect().top<=line)current=s}
    if(current&&current.id!==activeSection){activeSection=current.id;updateActiveSection()}
  };
  addEventListener('scroll',onScroll,{passive:true});
  onScroll();renderMenubar();setInterval(renderMenubar,30000);
}

function openEditor(id){
  editorId = (id===undefined||id===null) ? -1 : id;
  render();
  const target=document.getElementById('editor');
  if(target)target.scrollIntoView({behavior:'smooth',block:'center'});
  setTimeout(()=>{document.getElementById('editor-form')?.querySelector('input[name="name"]')?.focus()},180);
}
function closeEditor(){
  editorId=commands[2]?.id??null;
  render();
}
function validateEditor(){const f=$('#editor-form');if(!f)return;f.querySelector('[type="submit"]').disabled=!f.elements.name.value.trim()||!f.elements.command.value.trim();const dry=f.querySelector('[data-action="dryRunDraft"]');if(dry)dry.disabled=!f.elements.command.value.trim()}
function showDryRun(c,anchor){closePopover();popoverFocus=anchor;const ok=!c.failed,text=c.output||(ok?'（无输出）':'执行失败');$('#popover-layer').innerHTML=`<section class="popover" role="dialog" aria-label="试跑结果"><div class="row spread"><div class="row" style="gap:6px"><i class="dot ${ok?'':'failed'}"></i><h3>${escapeHTML(c.name||'命令试跑')}</h3><span class="${ok?'success':'danger'}" style="font-size:11.5px">${ok?'执行成功':'执行失败'}</span></div><button class="quiet" data-action="closeResult" aria-label="关闭结果">×</button></div><pre style="margin:10px 0;padding:10px;border-radius:var(--radius-7);background:var(--subtle);border:1px solid var(--line)">${escapeHTML(text)}</pre><div class="row spread"><button data-action="copyResult" ${c.output?'':'disabled'}>复制结果</button><span class="muted" style="font-size:11px">不计入历史</span></div></section>`;const rect=anchor.getBoundingClientRect(),p=$('.popover');p.style.left=Math.max(12,Math.min(rect.left,innerWidth-p.offsetWidth-12))+'px';p.style.top=Math.max(12,Math.min(rect.bottom+8,innerHeight-p.offsetHeight-12))+'px';p.querySelector('button').focus()}
function duplicateCmd(id){const idx=commands.findIndex(c=>c.id===id);if(idx<0)return;const orig=commands[idx],names=new Set(commands.map(c=>c.name));let name=`${orig.name} 副本`,n=2;while(names.has(name))name=`${orig.name} 副本 ${n++}`;commands.splice(idx+1,0,{...orig,id:Date.now(),name});markDirty();toast(`已复制「${name}」`);render()}
function confirmDialog(title,text,action,label){const holder=document.createElement('div');holder.id='confirmation';holder.className='backdrop';holder.style.zIndex=25;holder.innerHTML=`<section class="sheet confirmation" role="dialog" aria-modal="true" aria-label="${title}"><header class="sheet-head"><h2>${title}</h2></header><div class="form-body"><p>${escapeHTML(text)}</p></div><footer class="form-foot"><button data-action="cancelConfirm">取消</button><button class="primary" data-action="${action}">${label}</button></footer></section>`;document.body.append(holder);holder.querySelector('button').focus()}
function closeConfirmation(){pendingDissolveGroup=null;$('#confirmation')?.remove();$('#editor-form [data-action="delete"]')?.focus()}
function execute(id){const c=commands.find(c=>c.id===id);if(!c)return;records.unshift({id:Date.now(),name:c.name,command:c.command,success:!c.failed,time:'今天 '+new Date().toLocaleTimeString('zh-CN',{hour12:false}),output:(c.output||'').slice(0,500)});records=records.slice(0,100);markDirty();toast(`已模拟执行「${c.name}」`)}
function closePopover(restoreFocus=true){if(!$('#popover-layer').firstChild)return;const expanded=$('#editor-form input[name="group"]');if(expanded)expanded.setAttribute('aria-expanded','false');$('#popover-layer').innerHTML='';if(restoreFocus)popoverFocus?.focus();popoverFocus=null}
function positionGroupMenu(anchor){const menu=$('.combo-menu');if(!menu||!anchor)return;const rect=anchor.getBoundingClientRect();const scroller=anchor.closest('.form-body');const clip=scroller?scroller.getBoundingClientRect():{top:0,bottom:innerHeight};if(rect.bottom<=clip.top||rect.top>=clip.bottom||rect.bottom<=0||rect.top>=innerHeight){closePopover(false);return}menu.style.width=rect.width+'px';menu.style.left=Math.max(8,Math.min(rect.left,innerWidth-rect.width-8))+'px';const below=innerHeight-rect.bottom-12,h=menu.offsetHeight;menu.style.top=(h<=below||below>=rect.top-12?rect.bottom+4:Math.max(8,rect.top-h-4))+'px'}
function showGroupMenu(anchor,filterText=''){const input=anchor?.querySelector('input[name="group"]');if(!input)return;const q=filterText.trim().toLocaleLowerCase();const list=managedGroups().filter(g=>!q||g.toLocaleLowerCase().includes(q));if(!list.length){closePopover();return}const current=input.value.trim();$('#popover-layer').innerHTML=`<div class="combo-menu" role="listbox" aria-label="可选分组">${list.map((g,i)=>`<button type="button" class="combo-option ${g===current?'active':''}" role="option" aria-selected="${g===current?'true':'false'}" data-combo-option="${escapeHTML(g)}" data-combo-index="${i}"><span>${escapeHTML(g)}</span>${g===current?'<span class="muted">✓</span>':''}</button>`).join('')}</div>`;input.setAttribute('aria-expanded','true');popoverFocus=input;positionGroupMenu(anchor)}
function showResult(id,anchor){closePopover();const c=commands.find(c=>c.id===id);if(!c)return;popoverFocus=anchor;const result=autoState==='failed'?'执行失败':(c.output||'无输出');$('#popover-layer').innerHTML=`<section class="popover" role="dialog" aria-label="执行结果"><div class="row spread"><h3>${escapeHTML(c.name)}</h3><button class="quiet" data-action="closeResult" aria-label="关闭结果">×</button></div><pre>${escapeHTML(result)}</pre><button data-action="copyResult">复制结果</button></section>`;const rect=anchor.getBoundingClientRect(),p=$('.popover');p.style.left=Math.max(12,Math.min(rect.left,innerWidth-p.offsetWidth-12))+'px';p.style.top=Math.max(12,Math.min(rect.bottom+8,innerHeight-p.offsetHeight-12))+'px';p.querySelector('button').focus()}
async function copy(value){try{await navigator.clipboard.writeText(value);toast('已复制')}catch{toast('浏览器未允许复制，请选择文字复制')}}

let composingInput=null;
function updateInput(t){
  if(t.id==='palette-search'||t.id==='command-search'){query=t.value;selected=0;render(t.id)}
  else if(t.id==='history-search'){historyQuery=t.value;render(t.id)}
  else if(t.closest('#editor-form')){validateEditor();updateEditorHint();if(t.name==='group'&&$('.combo-menu'))showGroupMenu(t.closest('.combobox'),t.value)}
}
document.addEventListener('compositionstart',e=>{composingInput=e.target});
document.addEventListener('compositionend',e=>{composingInput=null;updateInput(e.target)});
document.addEventListener('input',e=>{if(!e.isComposing&&e.target!==composingInput)updateInput(e.target)});
document.addEventListener('change',e=>{
  if(e.target.id==='only-failed'){onlyFailed=e.target.checked;render()}
  if(e.target.id==='input-source'){settings.input=e.target.value;markDirty()}
  if(e.target.closest('#editor-form'))updateEditorHint();
});
document.addEventListener('submit',e=>{
  if(e.target.id!=='editor-form')return;e.preventDefault();const f=e.target;
  const old=commands.find(c=>c.id===editorId);
  const command={...old,id:(old?old.id:Date.now()),name:f.elements.name.value.trim(),command:f.elements.command.value,group:f.elements.group.value.trim(),directory:f.elements.directory.value,auto:f.elements.auto.checked,direct:f.elements.direct.checked,notify:f.elements.notify.checked,hidden:f.elements.hidden.checked};
  if(!command.name||!command.command.trim())return;
  if(old)commands[commands.indexOf(old)]=command;else commands.push(command);
  if(command.group&&!groupOrder.includes(command.group))groupOrder.push(command.group);
  pruneHiddenGroups();markDirty();
  if(editorOrigin){$('#modal-layer').innerHTML='';editorOrigin=null;render()}else render();
  toast('命令已保存到示例数据');
});

document.addEventListener('click',e=>{
  if($('#popover-layer').firstChild&&!e.target.closest('.popover,.combo-menu,.combobox')&&!e.target.closest('[data-result]')&&!e.target.closest('[data-pub-try]'))closePopover(false);
  if(!e.target.closest('input,button'))e.target.closest('.searchbox')?.querySelector('input')?.focus();
  const selectGroup=e.target.closest('[data-select-group]');
  if(selectGroup&&!e.target.closest('button')&&!e.target.closest('input')){selectedGroup=selectGroup.dataset.selectGroup;if(query){query=''}render();return}
  const b=e.target.closest('button');if(!b){if(!e.target.closest('.popover,.combo-menu,.combobox'))closePopover(false);return}

  // 对外演示外壳交互
  if(b.dataset.pubAutostate){autoState=b.dataset.pubAutostate;render();return}
  if(b.dataset.pubTry){runTryAction(b.dataset.pubTry);return}
  if(b.dataset.pubAction==='resetDemo'){restoreSeedData(false);render();return}

  // 主题切换
  if(b.id==='theme'){
    const dark=document.documentElement.dataset.theme!=='dark';
    document.documentElement.dataset.theme=dark?'dark':'light';
    b.innerHTML=(dark?SUN_SVG:MOON_SVG)+`<span class="pub-btn-text-hide">${dark?'浅色':'深色'}</span>`;
    return;
  }

  // 软件内部交互（保持原样）
  if(b.dataset.comboOption!==undefined){const input=$('#editor-form input[name="group"]');if(input){input.value=b.dataset.comboOption;updateEditorHint()}closePopover();return}
  if(b.dataset.navto){scrollToSection(b.dataset.navto);return}
  if(b.dataset.edit){openEditor(Number(b.dataset.edit));return}
  if(b.dataset.dryrun){const c=commands.find(x=>x.id===Number(b.dataset.dryrun));if(c)showDryRun(c,b);return}
  if(b.dataset.duplicate){duplicateCmd(Number(b.dataset.duplicate));return}
  if(b.dataset.execute){execute(Number(b.dataset.execute));return}
  if(b.dataset.result){showResult(Number(b.dataset.result),b);return}
  if(b.dataset.toggleGroup){const g=b.dataset.toggleGroup;if(g==='__UNGROUPED__'){hideUngrouped=!hideUngrouped;toast(hideUngrouped?'已隐藏「未分组」':'已恢复显示「未分组」')}else if(hiddenGroups.has(g)){hiddenGroups.delete(g);toast(`已恢复显示分组「${g}」`)}else{hiddenGroups.add(g);const paused=commands.filter(c=>c.group===g&&c.auto&&!c.hidden).length;toast(paused?`已隐藏「${g}」，${paused} 条自动执行已暂停`:`已隐藏分组「${g}」`)}markDirty();render();return}
  if(b.dataset.toggleCmd){const c=commands.find(x=>x.id===Number(b.dataset.toggleCmd));if(c){c.hidden=!c.hidden;markDirty();toast(c.hidden?(c.auto?`已隐藏「${c.name}」，自动执行已暂停`:`已隐藏「${c.name}」`):`已恢复显示「${c.name}」`);render()}return}
  if(b.dataset.renameGroup){renamingGroup=b.dataset.renameGroup;render();return}
  if(b.dataset.dissolveGroup){const g=b.dataset.dissolveGroup,cnt=commands.filter(c=>c.group===g).length;pendingDissolveGroup=g;confirmDialog('删除分组？',cnt?`将删除分组「${g}」，组内 ${cnt} 条命令会移入「未分组」，不会被删除。`:`将删除空分组「${g}」。`,'confirmDissolveGroup','删除分组');return}
  if(b.dataset.record){selectedRecord=Number(b.dataset.record);render();return}
  if(b.dataset.copyRecord){copy(records.find(r=>r.id===Number(b.dataset.copyRecord)).output);return}
  if(b.dataset.copyCmd){copy(records.find(r=>r.id===Number(b.dataset.copyCmd)).command);return}
  if(b.dataset.rerunRecord){const rec=records.find(r=>r.id===Number(b.dataset.rerunRecord));if(rec){const next={id:Date.now(),name:rec.name,command:rec.command,success:rec.success,time:'今天 '+new Date().toLocaleTimeString('zh-CN',{hour12:false}),output:rec.output};records.unshift(next);records=records.slice(0,100);if(onlyFailed&&next.success)onlyFailed=false;selectedRecord=next.id;markDirty();toast(`已重新模拟执行「${rec.name}」`);render()}return}
  if(b.dataset.toggle){settings[b.dataset.toggle]=!settings[b.dataset.toggle];b.setAttribute('aria-checked',settings[b.dataset.toggle]);markDirty();return}

  const action=b.dataset.action;
  if(action==='createGroup'){creatingGroup=true;render();return}
  if(action==='openSettings'){scrollToSection('commands');return}
  if(action==='add')openEditor();
  if(action==='cancelEditor')closeEditor();
  if(action==='clearSearch'){const label=b.closest('[data-screen-label]')?.dataset.screenLabel;const isHistory=label==='执行历史';if(isHistory)historyQuery='';else query='';selected=0;render(isHistory?'history-search':label==='命令管理'?'command-search':'palette-search')}
  if(action==='reopen'){render();return}
  if(action==='resetHistory'){historyQuery='';onlyFailed=false;render()}
  if(action==='delete')confirmDialog('删除命令？','将删除此命令。取消后保留编辑草稿。','confirmDelete','删除命令');
  if(action==='confirmDelete'){commands=commands.filter(c=>c.id!==editorId);pruneHiddenGroups();closeConfirmation();markDirty();if(editorOrigin){$('#modal-layer').innerHTML='';editorOrigin=null;render()}else render();toast('已删除示例命令')}
  if(action==='confirmDissolveGroup'){const g=pendingDissolveGroup;pendingDissolveGroup=null;closeConfirmation();if(g){groupOrder=managedGroups().filter(x=>x!==g);hiddenGroups.delete(g);commands.forEach(c=>{if(c.group===g)c.group=''});if(selectedGroup===g)selectedGroup=managedGroups().find(x=>commands.some(c=>c.group===x))||'__UNGROUPED__';markDirty();toast(`已删除分组「${g}」，组内命令移入未分组`);render()}}
  if(action==='cancelConfirm'){pendingDissolveGroup=null;closeConfirmation()}
  if(action==='clearHistory')confirmDialog('清空执行历史？','清空示例中的全部执行记录，点击顶部「重置示例」或刷新可恢复。','confirmClear','清空历史');
  if(action==='confirmClear'){records=[];closeConfirmation();markDirty();render()}
  if(action==='closeResult')closePopover();
  if(action==='toggleGroupMenu'){const box=b.closest('.combobox');if($('.combo-menu'))closePopover();else{box?.querySelector('input')?.focus();showGroupMenu(box,'')}return}
  if(action==='copyResult')copy($('.popover pre').textContent);
  if(action==='dryRunDraft'){const f=$('#editor-form');if(f&&f.elements.command.value.trim()){const old=commands.find(c=>c.id===editorId);showDryRun({name:f.elements.name.value.trim()||'命令试跑',command:f.elements.command.value,output:old?.output||'模拟试跑输出（演示页不执行真实 shell）',failed:old?.failed},b)}return}
  if(action==='revealConfig')toast('正式版本在 Finder 中定位 ~/.config/menu-bar-executor/settings.json');
  if(action==='directory')toast('目录选择示意：正式版本打开 macOS 目录选择器；演示页可直接填写路径');
  if(action==='notification')toast('正式版本打开系统通知设置；演示页不读取系统权限');
  if(action==='shortcut')toast('快捷键录制示意：正式版本使用原生录制控件');
  if(action==='clearShortcut'){settings.shortcut='';markDirty();render()}
  if(action==='export')toast('导出示意：正式版本选择位置保存 JSON 配置');
  if(action==='import')confirmDialog('导入配置','正式版本先选择 JSON 文件，再确认替换命令、分组和通用设置。演示页不读取或覆盖真实配置。','closeImport','知道了');
  if(action==='closeImport')closeConfirmation();
});

let lastPointer;
document.addEventListener('pointermove',e=>{if(lastPointer?.x===e.clientX&&lastPointer?.y===e.clientY)return;lastPointer={x:e.clientX,y:e.clientY};if($('#modal-layer').firstChild||$('#popover-layer').firstChild)return;const row=e.target.closest('.palette-row');if(!row)return;selected=Number(row.dataset.index);paintSelection(false)});

document.addEventListener('keydown',e=>{
  if(e.isComposing||e.keyCode===229)return;
  if(e.key==='Escape'){e.preventDefault();if($('#confirmation'))closeConfirmation();else if($('#popover-layer').firstChild)closePopover();else if($('#modal-layer').firstChild)closeEditor();else if(query){query='';render('palette-search')}return}
  const comboMenu=$('.combo-menu');
  if(comboMenu&&e.key==='Tab'){closePopover(false)}
  else if(comboMenu&&(e.key==='ArrowDown'||e.key==='ArrowUp'||e.key==='Enter')){const opts=[...comboMenu.querySelectorAll('.combo-option')];if(opts.length){const idx=opts.findIndex(o=>o.classList.contains('active'));if(e.key==='ArrowDown'||e.key==='ArrowUp'){e.preventDefault();const next=e.key==='ArrowDown'?(idx+1)%opts.length:(idx<=0?opts.length-1:idx-1);opts.forEach((o,i)=>{o.classList.toggle('active',i===next);o.setAttribute('aria-selected',i===next?'true':'false')});opts[next].scrollIntoView({block:'nearest'});return}if(e.key==='Enter'&&idx>=0){e.preventDefault();opts[idx].click();return}}}
  else if(!comboMenu&&document.activeElement?.matches?.('#editor-form input[name="group"]')&&(e.key==='ArrowDown'||e.key==='ArrowUp')){e.preventDefault();showGroupMenu(document.activeElement.closest('.combobox'),'');return}
  if($('#editor-form')&&e.metaKey&&e.key==='Enter'){e.preventDefault();const f=$('#editor-form');if(!f.querySelector('[type="submit"]').disabled)f.requestSubmit();return}
  const scope=$('#confirmation')||$('#modal-layer .sheet')||$('.popover');
  if(scope){if(e.key==='Tab'){const focusable=[...scope.querySelectorAll('button:not(:disabled),input,textarea,select')];const first=focusable[0],last=focusable.at(-1);if(e.shiftKey&&document.activeElement===first){e.preventDefault();last.focus()}else if(!e.shiftKey&&document.activeElement===last){e.preventDefault();first.focus()}}return}
  if((e.key==='Enter'||e.key===' ')&&document.activeElement?.matches?.('[data-select-group]')){e.preventDefault();const key=document.activeElement.dataset.selectGroup;selectedGroup=key;if(query)query='';render();document.querySelector(`[data-select-group="${CSS.escape(key)}"]`)?.focus();return}
  if(e.metaKey&&e.key===','){e.preventDefault();scrollToSection('commands');return}
  const list=visibleFiltered();if(e.metaKey&&e.key.toLowerCase()==='e'&&list[selected]){e.preventDefault();openEditor(list[selected].id);return}if(e.metaKey&&/^[1-9]$/.test(e.key)){e.preventDefault();if(list[Number(e.key)-1])execute(list[Number(e.key)-1].id);return}
  if(document.activeElement?.matches?.('input,textarea,select,button'))return;
  if(e.key==='ArrowDown'||e.key==='ArrowUp'){e.preventDefault();selected=Math.max(0,Math.min(list.length-1,selected+(e.key==='ArrowDown'?1:-1)));paintSelection(true)}
  if(e.key==='Enter'&&list[selected]){e.preventDefault();execute(list[selected].id)}
});

window.addEventListener('resize',()=>{if($('.combo-menu'))positionGroupMenu($('#editor-form .combobox'))});
document.addEventListener('scroll',()=>{if($('.combo-menu'))positionGroupMenu($('#editor-form .combobox'))},true);
window.addEventListener('hashchange',()=>{const next=location.hash.slice(1);if(next)scrollToSection(next)});

render();initSectionObserver();
if(location.hash){const id=location.hash.slice(1);setTimeout(()=>{document.getElementById(id)?.scrollIntoView({block:'start'})},60)}
