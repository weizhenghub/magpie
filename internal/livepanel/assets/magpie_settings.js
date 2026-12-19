// General-page controls use Magpie's native palette and preference rows.
(async () => {
  'use strict';
  const general = document.querySelector('#setPage-general .prefs');
  if (!general) return;

  // This page is injected into Magpie's own Settings, whose base locale is
  // English. Keep the sidebar's labels here so the settings rows can follow
  // Magpie's language without depending on the sidebar WebView's own locale.
  const L = {
    zh: {
      'Live stream sidebar': '实时流侧栏',
      'Sidebar appearance, status and interaction settings': '侧栏外观、状态与交互设置',
      'Reading sidebar status…': '正在读取侧栏状态…',
      'Off · floating ball and sidebar are hidden': '已关闭，悬浮球和侧栏均隐藏',
      'On · everything is hidden for this run': '已开启 · 本次运行已全部隐藏',
      'S1 · expands for requests': 'S1 · 有请求自动展开',
      'S2 · stays collapsed': 'S2 · 保持收起',
      'Docked · appears for requests': '磁吸 · 有请求自动显示',
      'Idle': '当前空闲',
      '{n} requests kept': '保留 {n} 个请求',
      '1 request kept': '保留 1 个请求',
      'Appearance': '外观',
      'Skin': '皮肤',
      'RelayMeter original': 'RelayMeter 原版',
      'Magpie blend': 'Magpie 融合',
      'Minimal': '简洁',
      'Color theme': '明暗主题',
      'Follow Magpie': '跟随 Magpie',
      'RelayMeter light': 'RelayMeter 浅色',
      'RelayMeter day': 'RelayMeter 日间',
      'Dark': '深色',
      'Endpoint list text size': '端点列表字号',
      'Small': '小',
      'Medium': '中',
      'Large': '大',
      'Borderless cards': '卡片无边框',
      'Status': '状态',
      'Show request details': '显示请求详情',
      'Shows phase, upstream, first byte, traffic, idle time and error reason': '展示阶段、上游、首字节、流量、静默时间及错误原因',
      'Window and concurrency': '窗口与并发',
      'Floating ball': '悬浮球模式',
      'When off, docks to the right of the main window': '关闭后磁吸在主窗口右侧',
      'Keep floating ball and sidebar on top': '悬浮球及侧栏置顶',
      'Allow concurrent cards': '允许并发卡片',
      'Extend columns automatically': '自动延展列数',
      'Minimum columns': '最少列数',
      'Maximum columns': '最多列数',
      'Endpoint list height (vh)': '端点列表高度（vh）',
      'Tools and retention': '工具与保留',
      'Keep tools section visible': '工具容器常驻',
      'Keep finished cards (seconds)': '完成后保留（秒）',
      'Keep tool cards (seconds)': '工具卡保留（秒）',
      'Tool card limit': '工具卡上限',
      'Idle timeouts': '静默超时',
      'Thinking idle timeout (seconds)': '思考静默（秒）',
      'Thinking to text timeout (seconds)': '思考到正文（秒）',
      'Text idle timeout (seconds)': '正文静默（秒）',
      'Hide / restore all': '全部隐藏／恢复',
      'Follow Magpie appearance': '跟随 Magpie 外观',
      'Show / hide live stream': '显示／隐藏实时流',
      'Sidebar settings': '侧栏设置',
      '{skin} · {theme}. Floating ball S1/S2, X to collapse, docking and scrolling follow RelayMeter.': '{skin} · {theme}。悬浮球 S1/S2、X 收起、磁吸和滚动沿用 RelayMeter 交互。',
      'Saving…': '正在保存…',
      'Saved, applies immediately': '已保存，立即生效',
      'Saving failed, try again': '保存失败，请重试',
      'Could not read sidebar status': '侧栏状态读取失败',
      'Window action failed': '窗口操作失败',
    },
    'zh-TW': {
      'Live stream sidebar': '即時流側欄',
      'Sidebar appearance, status and interaction settings': '側欄外觀、狀態與互動設定',
      'Reading sidebar status…': '正在讀取側欄狀態…',
      'Off · floating ball and sidebar are hidden': '已關閉，懸浮球與側欄均隱藏',
      'On · everything is hidden for this run': '已開啟 · 本次執行已全部隱藏',
      'S1 · expands for requests': 'S1 · 有請求自動展開',
      'S2 · stays collapsed': 'S2 · 保持收起',
      'Docked · appears for requests': '磁吸 · 有請求自動顯示',
      'Idle': '目前閒置',
      '{n} requests kept': '保留 {n} 個請求',
      '1 request kept': '保留 1 個請求',
      'Appearance': '外觀',
      'Skin': '外觀樣式',
      'RelayMeter original': 'RelayMeter 原版',
      'Magpie blend': 'Magpie 融合',
      'Minimal': '簡潔',
      'Color theme': '明暗主題',
      'Follow Magpie': '跟隨 Magpie',
      'RelayMeter light': 'RelayMeter 淺色',
      'RelayMeter day': 'RelayMeter 日間',
      'Dark': '深色',
      'Endpoint list text size': '端點列表字級',
      'Small': '小',
      'Medium': '中',
      'Large': '大',
      'Borderless cards': '卡片無邊框',
      'Status': '狀態',
      'Show request details': '顯示請求詳情',
      'Shows phase, upstream, first byte, traffic, idle time and error reason': '顯示階段、上游、首位元組、流量、靜默時間及錯誤原因',
      'Window and concurrency': '視窗與並行',
      'Floating ball': '懸浮球模式',
      'When off, docks to the right of the main window': '關閉後磁吸在主視窗右側',
      'Keep floating ball and sidebar on top': '懸浮球及側欄置頂',
      'Allow concurrent cards': '允許並行卡片',
      'Extend columns automatically': '自動延展欄數',
      'Minimum columns': '最少欄數',
      'Maximum columns': '最多欄數',
      'Endpoint list height (vh)': '端點列表高度（vh）',
      'Tools and retention': '工具與保留',
      'Keep tools section visible': '工具容器常駐',
      'Keep finished cards (seconds)': '完成後保留（秒）',
      'Keep tool cards (seconds)': '工具卡保留（秒）',
      'Tool card limit': '工具卡上限',
      'Idle timeouts': '靜默逾時',
      'Thinking idle timeout (seconds)': '思考靜默（秒）',
      'Thinking to text timeout (seconds)': '思考到正文（秒）',
      'Text idle timeout (seconds)': '正文靜默（秒）',
      'Hide / restore all': '全部隱藏／恢復',
      'Follow Magpie appearance': '跟隨 Magpie 外觀',
      'Show / hide live stream': '顯示／隱藏即時流',
      'Sidebar settings': '側欄設定',
      '{skin} · {theme}. Floating ball S1/S2, X to collapse, docking and scrolling follow RelayMeter.': '{skin} · {theme}。懸浮球 S1/S2、X 收起、磁吸和捲動沿用 RelayMeter 互動。',
      'Saving…': '正在儲存…',
      'Saved, applies immediately': '已儲存，立即生效',
      'Saving failed, try again': '儲存失敗，請重試',
      'Could not read sidebar status': '側欄狀態讀取失敗',
      'Window action failed': '視窗操作失敗',
    },
    ja: {
      'Live stream sidebar': 'ライブストリームサイドバー',
      'Sidebar appearance, status and interaction settings': 'サイドバーの外観、状態、操作設定',
      'Reading sidebar status…': 'サイドバーの状態を読み込み中…',
      'Off · floating ball and sidebar are hidden': 'オフ · フローティングボールとサイドバーは非表示',
      'On · everything is hidden for this run': 'オン · この実行ではすべて非表示',
      'S1 · expands for requests': 'S1 · リクエストで自動展開',
      'S2 · stays collapsed': 'S2 · 折りたたみを維持',
      'Docked · appears for requests': 'ドッキング · リクエストで自動表示',
      'Idle': 'アイドル',
      '{n} requests kept': '{n} 件のリクエストを保持',
      '1 request kept': '1 件のリクエストを保持',
      'Appearance': '外観',
      'Skin': 'スキン',
      'RelayMeter original': 'RelayMeter オリジナル',
      'Magpie blend': 'Magpie ブレンド',
      'Minimal': 'ミニマル',
      'Color theme': 'カラーテーマ',
      'Follow Magpie': 'Magpie に従う',
      'RelayMeter light': 'RelayMeter ライト',
      'RelayMeter day': 'RelayMeter デイ',
      'Dark': 'ダーク',
      'Endpoint list text size': 'エンドポイント一覧の文字サイズ',
      'Small': '小',
      'Medium': '中',
      'Large': '大',
      'Borderless cards': 'カードの枠線なし',
      'Status': '状態',
      'Show request details': 'リクエスト詳細を表示',
      'Shows phase, upstream, first byte, traffic, idle time and error reason': 'フェーズ、上流、初回バイト、通信量、無通信時間、エラー理由を表示',
      'Window and concurrency': 'ウィンドウと並列',
      'Floating ball': 'フローティングボール',
      'When off, docks to the right of the main window': 'オフにするとメインウィンドウの右側にドッキング',
      'Keep floating ball and sidebar on top': 'フローティングボールとサイドバーを最前面に固定',
      'Allow concurrent cards': '並列カードを許可',
      'Extend columns automatically': '列数を自動で拡張',
      'Minimum columns': '最小列数',
      'Maximum columns': '最大列数',
      'Endpoint list height (vh)': 'エンドポイント一覧の高さ (vh)',
      'Tools and retention': 'ツールと保持',
      'Keep tools section visible': 'ツールセクションを常に表示',
      'Keep finished cards (seconds)': '完了カードの保持 (秒)',
      'Keep tool cards (seconds)': 'ツールカードの保持 (秒)',
      'Tool card limit': 'ツールカード上限',
      'Idle timeouts': '無通信タイムアウト',
      'Thinking idle timeout (seconds)': '思考の無通信 (秒)',
      'Thinking to text timeout (seconds)': '思考から本文 (秒)',
      'Text idle timeout (seconds)': '本文の無通信 (秒)',
      'Hide / restore all': 'すべて非表示／復元',
      'Follow Magpie appearance': 'Magpie の外観に従う',
      'Show / hide live stream': 'ライブストリームの表示／非表示',
      'Sidebar settings': 'サイドバー設定',
      '{skin} · {theme}. Floating ball S1/S2, X to collapse, docking and scrolling follow RelayMeter.': '{skin} · {theme}。フローティングボール S1/S2、X で折りたたみ、ドッキングとスクロールは RelayMeter の操作に従います。',
      'Saving…': '保存中…',
      'Saved, applies immediately': '保存しました。すぐに反映されます',
      'Saving failed, try again': '保存に失敗しました。再試行してください',
      'Could not read sidebar status': 'サイドバーの状態を読み込めませんでした',
      'Window action failed': 'ウィンドウ操作に失敗しました',
    },
    de: {
      'Live stream sidebar': 'Live-Stream-Seitenleiste',
      'Sidebar appearance, status and interaction settings': 'Erscheinungsbild, Zustand und Interaktion der Seitenleiste',
      'Reading sidebar status…': 'Status der Seitenleiste wird gelesen…',
      'Off · floating ball and sidebar are hidden': 'Aus · Schwebe-Button und Seitenleiste sind ausgeblendet',
      'On · everything is hidden for this run': 'An · Für diesen Lauf alles ausgeblendet',
      'S1 · expands for requests': 'S1 · klappt bei Anfragen auf',
      'S2 · stays collapsed': 'S2 · bleibt eingeklappt',
      'Docked · appears for requests': 'Angedockt · erscheint bei Anfragen',
      'Idle': 'Leerlauf',
      '{n} requests kept': '{n} Anfragen behalten',
      '1 request kept': '1 Anfrage behalten',
      'Appearance': 'Darstellung',
      'Skin': 'Skin',
      'RelayMeter original': 'RelayMeter Original',
      'Magpie blend': 'Magpie-Mix',
      'Minimal': 'Minimal',
      'Color theme': 'Farbschema',
      'Follow Magpie': 'Magpie folgen',
      'RelayMeter light': 'RelayMeter hell',
      'RelayMeter day': 'RelayMeter Tag',
      'Dark': 'Dunkel',
      'Endpoint list text size': 'Schriftgröße der Endpunktliste',
      'Small': 'Klein',
      'Medium': 'Mittel',
      'Large': 'Groß',
      'Borderless cards': 'Karten ohne Rahmen',
      'Status': 'Zustand',
      'Show request details': 'Anfragedetails anzeigen',
      'Shows phase, upstream, first byte, traffic, idle time and error reason': 'Zeigt Phase, Upstream, erstes Byte, Datenverkehr, Leerlaufzeit und Fehlergrund',
      'Window and concurrency': 'Fenster und Parallelität',
      'Floating ball': 'Schwebe-Button',
      'When off, docks to the right of the main window': 'Aus: dockt rechts am Hauptfenster an',
      'Keep floating ball and sidebar on top': 'Schwebe-Button und Seitenleiste immer im Vordergrund',
      'Allow concurrent cards': 'Parallele Karten erlauben',
      'Extend columns automatically': 'Spalten automatisch erweitern',
      'Minimum columns': 'Mindestspalten',
      'Maximum columns': 'Höchstspalten',
      'Endpoint list height (vh)': 'Höhe der Endpunktliste (vh)',
      'Tools and retention': 'Werkzeuge und Aufbewahrung',
      'Keep tools section visible': 'Werkzeugbereich immer anzeigen',
      'Keep finished cards (seconds)': 'Fertige Karten behalten (Sekunden)',
      'Keep tool cards (seconds)': 'Werkzeugkarten behalten (Sekunden)',
      'Tool card limit': 'Obergrenze für Werkzeugkarten',
      'Idle timeouts': 'Leerlauf-Timeouts',
      'Thinking idle timeout (seconds)': 'Thinking-Leerlauf (Sekunden)',
      'Thinking to text timeout (seconds)': 'Thinking bis Text (Sekunden)',
      'Text idle timeout (seconds)': 'Text-Leerlauf (Sekunden)',
      'Hide / restore all': 'Alle ausblenden / wiederherstellen',
      'Follow Magpie appearance': 'Magpie-Darstellung folgen',
      'Show / hide live stream': 'Live-Stream ein-/ausblenden',
      'Sidebar settings': 'Seitenleisten-Einstellungen',
      '{skin} · {theme}. Floating ball S1/S2, X to collapse, docking and scrolling follow RelayMeter.': '{skin} · {theme}. Schwebe-Button S1/S2, X zum Einklappen, Andocken und Scrollen folgen RelayMeter.',
      'Saving…': 'Speichern…',
      'Saved, applies immediately': 'Gespeichert, wirkt sofort',
      'Saving failed, try again': 'Speichern fehlgeschlagen, bitte erneut versuchen',
      'Could not read sidebar status': 'Status der Seitenleiste konnte nicht gelesen werden',
      'Window action failed': 'Fensteraktion fehlgeschlagen',
    },
    ko: {
      'Live stream sidebar': '라이브 스트림 사이드바',
      'Sidebar appearance, status and interaction settings': '사이드바 모양, 상태 및 상호 작용 설정',
      'Reading sidebar status…': '사이드바 상태를 불러오는 중…',
      'Off · floating ball and sidebar are hidden': '끔 · 플로팅 버튼과 사이드바 모두 숨김',
      'On · everything is hidden for this run': '켬 · 이번 실행에서는 모두 숨김',
      'S1 · expands for requests': 'S1 · Request 시 자동 펼침',
      'S2 · stays collapsed': 'S2 · 접힌 상태 유지',
      'Docked · appears for requests': '도킹 · Request 시 자동 표시',
      'Idle': '유휴',
      '{n} requests kept': 'Request {n}개 보관',
      '1 request kept': 'Request 1개 보관',
      'Appearance': '모양',
      'Skin': '스킨',
      'RelayMeter original': 'RelayMeter 원본',
      'Magpie blend': 'Magpie 블렌드',
      'Minimal': '미니멀',
      'Color theme': '색상 테마',
      'Follow Magpie': 'Magpie 따르기',
      'RelayMeter light': 'RelayMeter 라이트',
      'RelayMeter day': 'RelayMeter 데이',
      'Dark': '다크',
      'Endpoint list text size': 'Endpoint 목록 글자 크기',
      'Small': '작게',
      'Medium': '보통',
      'Large': '크게',
      'Borderless cards': '카드 테두리 없음',
      'Status': '상태',
      'Show request details': 'Request 상세 표시',
      'Shows phase, upstream, first byte, traffic, idle time and error reason': '단계, Upstream, 첫 바이트, 트래픽, 유휴 시간 및 오류 이유 표시',
      'Window and concurrency': '창과 병렬 처리',
      'Floating ball': '플로팅 버튼 모드',
      'When off, docks to the right of the main window': '끄면 메인 창 오른쪽에 도킹',
      'Keep floating ball and sidebar on top': '플로팅 버튼과 사이드바 항상 위에 표시',
      'Allow concurrent cards': '병렬 카드 허용',
      'Extend columns automatically': '열 수 자동 확장',
      'Minimum columns': '최소 열 수',
      'Maximum columns': '최대 열 수',
      'Endpoint list height (vh)': 'Endpoint 목록 높이 (vh)',
      'Tools and retention': '툴과 보관',
      'Keep tools section visible': '툴 영역 항상 표시',
      'Keep finished cards (seconds)': '완료된 카드 보관 (초)',
      'Keep tool cards (seconds)': '툴 카드 보관 (초)',
      'Tool card limit': '툴 카드 상한',
      'Idle timeouts': '유휴 시간 초과',
      'Thinking idle timeout (seconds)': 'Thinking 유휴 (초)',
      'Thinking to text timeout (seconds)': 'Thinking에서 본문까지 (초)',
      'Text idle timeout (seconds)': '본문 유휴 (초)',
      'Hide / restore all': '모두 숨기기 / 복원',
      'Follow Magpie appearance': 'Magpie 모양 따르기',
      'Show / hide live stream': '라이브 스트림 표시 / 숨기기',
      'Sidebar settings': '사이드바 설정',
      '{skin} · {theme}. Floating ball S1/S2, X to collapse, docking and scrolling follow RelayMeter.': '{skin} · {theme}. 플로팅 버튼 S1/S2, X로 접기, 도킹 및 스크롤은 RelayMeter 방식을 따릅니다.',
      'Saving…': '저장 중…',
      'Saved, applies immediately': '저장했어요. 바로 적용됩니다',
      'Saving failed, try again': '저장하지 못했어요. 다시 시도해 주세요',
      'Could not read sidebar status': '사이드바 상태를 읽을 수 없어요',
      'Window action failed': '창 작업에 실패했어요',
    },
  };

  function curLang() {
    const l = (document.documentElement.lang || 'en').replace('_', '-');
    if (l === 'zh-TW' || l.startsWith('zh-TW') || l.startsWith('zh-Hant')) return 'zh-TW';
    if (l === 'zh' || l.startsWith('zh')) return 'zh';
    if (l.startsWith('ja')) return 'ja';
    if (l.startsWith('de')) return 'de';
    if (l.startsWith('ko')) return 'ko';
    return 'en';
  }
  function tr(key, vars) {
    let text = L[curLang()]?.[key] ?? key;
    if (vars) for (const k of Object.keys(vars)) text = text.split('{' + k + '}').join(String(vars[k]));
    return text;
  }
  const offLabel = () => (typeof t === 'function' ? t('Off') : 'Off');
  const onLabel = () => (typeof t === 'function' ? t('On') : 'On');

  const style = document.createElement('style');
  style.textContent = `
    #relay-controls{position:fixed;right:18px;bottom:14px;z-index:90;display:none;gap:6px}
    #relay-controls button{padding:7px 12px;border:1px solid var(--line);border-radius:14px;background:var(--card);color:var(--fg);cursor:pointer}
    #relay-settings{margin:0 0 12px;border:1px solid var(--line);border-radius:12px;background:var(--card)}
    #relay-settings>summary{padding:12px 16px;cursor:pointer;color:var(--fg-2)}
    #relay-settings .row{padding:12px 16px;gap:16px}
    #relay-settings h4{margin:12px 16px 0;color:var(--muted);font-size:12px;font-weight:500}
    #relay-settings input[type=number]{width:80px;padding:5px 7px}
    #relay-settings input{background:var(--pill);color:var(--fg);border:1px solid var(--line);border-radius:7px;font:inherit}
    #relay-settings .relay-preview{margin:12px 16px;padding:12px;border-radius:10px;background:var(--pill);color:var(--fg-2);font-size:12px}
    #relay-save-status{min-height:18px;margin:8px 16px;color:var(--muted);font-size:12px}
    #relay-settings .relay-actions{display:flex;gap:10px;padding:8px 16px 16px;flex-wrap:wrap}
    #relay-settings .relay-actions button{color:var(--accent);background:var(--accent-soft);border:0;border-radius:8px;padding:6px 10px;cursor:pointer}
    @media(max-width:540px){#relay-settings .row{flex-wrap:wrap}#relay-controls{right:8px;bottom:8px}}
  `;
  document.head.append(style);

  const textRefs = [], attrRefs = [];
  function setText(el, key) {
    textRefs.push([el, key]);
    el.textContent = tr(key);
    return el;
  }

  const row = document.createElement('div');
  row.id = 'relay-live-row'; row.className = 'row pref';
  const who = document.createElement('div'); who.className = 'who';
  const title = document.createElement('div'); title.className = 'name';
  const liveStatus = document.createElement('div'); liveStatus.className = 'sub'; liveStatus.id = 'relay-live-status'; liveStatus.setAttribute('role', 'status');
  const enabledBox = document.createElement('div'); enabledBox.id = 'relay-live-enabled';
  who.append(setText(title, 'Live stream sidebar'), setText(liveStatus, 'Reading sidebar status…'));
  row.append(who, enabledBox);

  const section = document.createElement('details'); section.id = 'relay-settings';
  const summary = document.createElement('summary');
  const fieldsBox = document.createElement('div'); fieldsBox.id = 'relay-fields';
  const preview = document.createElement('div'); preview.className = 'relay-preview'; preview.id = 'relay-preview';
  const actions = document.createElement('div'); actions.className = 'relay-actions';
  const showHide = document.createElement('button'); showHide.type = 'button'; showHide.id = 'relay-show-hide';
  const follow = document.createElement('button'); follow.type = 'button'; follow.id = 'relay-follow';
  actions.append(setText(showHide, 'Hide / restore all'), setText(follow, 'Follow Magpie appearance'));
  const status = document.createElement('div'); status.id = 'relay-save-status'; status.setAttribute('role', 'status'); status.setAttribute('aria-live', 'polite');
  section.append(setText(summary, 'Sidebar appearance, status and interaction settings'), fieldsBox, preview, actions, status);
  general.prepend(row, section);

  const fields = [
    ['Appearance', 'skin', 'Skin', 'choice', [['relaymeter', 'RelayMeter original'], ['magpie', 'Magpie blend'], ['minimal', 'Minimal']]],
    ['Appearance', 'theme', 'Color theme', 'choice', [['follow', 'Follow Magpie'], ['light', 'RelayMeter light'], ['day', 'RelayMeter day'], ['dark', 'Dark']]],
    ['Appearance', 'font', 'Endpoint list text size', 'choice', [['small', 'Small'], ['medium', 'Medium'], ['large', 'Large']]],
    ['Appearance', 'frameless', 'Borderless cards', 'bool'],
    ['Status', 'details', 'Show request details', 'bool', null, 'Shows phase, upstream, first byte, traffic, idle time and error reason'],
    ['Window and concurrency', 'floatBall', 'Floating ball', 'bool', null, 'When off, docks to the right of the main window'],
    ['Window and concurrency', 'top', 'Keep floating ball and sidebar on top', 'bool'],
    ['Window and concurrency', 'concurrent', 'Allow concurrent cards', 'bool'],
    ['Window and concurrency', 'extend', 'Extend columns automatically', 'bool'],
    ['Window and concurrency', 'minCols', 'Minimum columns', 'number', [1, 6]],
    ['Window and concurrency', 'maxCols', 'Maximum columns', 'number', [1, 6]],
    ['Window and concurrency', 'epListVh', 'Endpoint list height (vh)', 'number', [5, 90]],
    ['Tools and retention', 'toolsAlways', 'Keep tools section visible', 'bool'],
    ['Tools and retention', 'doneSec', 'Keep finished cards (seconds)', 'number', [1, 300]],
    ['Tools and retention', 'toolsSec', 'Keep tool cards (seconds)', 'number', [1, 300]],
    ['Tools and retention', 'toolsCap', 'Tool card limit', 'number', [1, 100]],
    ['Idle timeouts', 'thinkingSec', 'Thinking idle timeout (seconds)', 'number', [1, 600]],
    ['Idle timeouts', 'gapSec', 'Thinking to text timeout (seconds)', 'number', [1, 600]],
    ['Idle timeouts', 'textSec', 'Text idle timeout (seconds)', 'number', [1, 600]],
  ];
  let prefs = null, queue = Promise.resolve(), saving = 0, reading = false, lastView = null, saveState = null;
  const inputs = new Map();
  function boolControl(key, value) {
    return segs([['off', offLabel()], ['on', onLabel()]], value ? 'on' : 'off', v => save({ [key]: v === 'on' }));
  }
  let group = '';
  for (const [heading, key, label, type, options, note] of fields) {
    if (group !== heading) {
      fieldsBox.append(setText(document.createElement('h4'), heading));
      group = heading;
    }
    const item = document.createElement('div'); item.className = 'row pref';
    const itemWho = document.createElement('div'); itemWho.className = 'who';
    const name = setText(document.createElement('label'), label); name.className = 'name';
    if (type === 'number') name.htmlFor = 'relay-pref-' + key;
    itemWho.append(name);
    if (note) { const sub = setText(document.createElement('div'), note); sub.className = 'sub'; itemWho.append(sub); }
    const control = document.createElement(type === 'bool' || type === 'choice' ? 'div' : 'input');
    control.id = 'relay-pref-' + key;
    attrRefs.push([control, 'aria-label', label]);
    control.setAttribute('aria-label', tr(label));
    if (type === 'number') {
      control.type = 'number'; control.min = options[0]; control.max = options[1]; control.step = '1';
      control.onchange = () => { if (control.reportValidity()) save({ [key]: Number(control.value) }); };
    }
    inputs.set(key, { control, type, options });
    item.append(itemWho, control); fieldsBox.append(item);
  }

  const shortcuts = document.createElement('div'); shortcuts.id = 'relay-controls';
  const toggleBtn = document.createElement('button'); toggleBtn.id = 'relay-toggle'; toggleBtn.type = 'button';
  const configBtn = document.createElement('button'); configBtn.id = 'relay-config'; configBtn.type = 'button';
  shortcuts.append(setText(toggleBtn, 'Show / hide live stream'), setText(configBtn, 'Sidebar settings'));
  document.body.append(shortcuts);

  function syncShortcuts() {
    shortcuts.style.display = prefs && prefs.enabled ? 'flex' : 'none';
  }
  function optionLabel(key, value) {
    const def = fields.find(f => f[1] === key);
    const label = def?.[4]?.find(([v]) => v === value)?.[1] ?? value;
    return tr(label);
  }
  function draw(force = false) {
    if (!prefs) return;
    enabledBox.replaceChildren(boolControl('enabled', prefs.enabled));
    for (const [key, { control, type, options }] of inputs) {
      if (type === 'bool') control.replaceChildren(boolControl(key, prefs[key]));
      else if (type === 'choice') control.replaceChildren(segs(options.map(([value, text]) => [value, tr(text)]), prefs[key], value => save({ [key]: value })));
      else if (force || document.activeElement !== control) control.value = prefs[key];
    }
    preview.textContent = tr('{skin} · {theme}. Floating ball S1/S2, X to collapse, docking and scrolling follow RelayMeter.', {
      skin: optionLabel('skin', prefs.skin),
      theme: optionLabel('theme', prefs.theme),
    });
    syncShortcuts();
  }
  function showSaveState() {
    status.textContent = saveState ? tr(saveState.key, saveState.vars) : '';
  }
  function setSaveState(key, vars) {
    saveState = key ? { key, vars } : null;
    showSaveState();
  }
  function showStatus(v) {
    if (!v || !prefs) return;
    if (!prefs.enabled) { liveStatus.textContent = tr('Off · floating ball and sidebar are hidden'); return; }
    if (v.allHidden) { liveStatus.textContent = tr('On · everything is hidden for this run'); return; }
    const mode = prefs.floatBall
      ? (v.showOnStream ? tr('S1 · expands for requests') : tr('S2 · stays collapsed'))
      : tr('Docked · appears for requests');
    const count = Object.keys(v.requests || {}).length;
    const kept = count === 0 ? tr('Idle') : count === 1 ? tr('1 request kept') : tr('{n} requests kept', { n: count });
    liveStatus.textContent = `${mode} · ${kept}`;
  }
  function relabel() {
    for (const [el, key] of textRefs) el.textContent = tr(key);
    for (const [el, attr, key] of attrRefs) el.setAttribute(attr, tr(key));
    showSaveState();
    if (lastView) showStatus(lastView);
  }
  function save(patch) {
    saving++;
    queue = queue.then(async () => {
      setSaveState('Saving…');
      const r = await fetch('/lab/prefs', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(patch) });
      if (!r.ok) throw Error(tr('Saving failed, try again'));
      const v = await read(); prefs = v.prefs; lastView = v; draw(true); showStatus(v);
      setSaveState('Saved, applies immediately');
    }).catch(async e => {
      setSaveState(null);
      status.textContent = e.message;
      try { const v = await read(); prefs = v.prefs; lastView = v; draw(true); showStatus(v); } catch { /* keep the error shown */ }
    }).finally(() => saving--);
    return queue;
  }
  async function read() {
    const r = await fetch('/lab/panel', { cache: 'no-store' });
    if (!r.ok) throw Error(tr('Could not read sidebar status'));
    return r.json();
  }
  async function refresh() {
    if (reading || saving) return;
    reading = true;
    const lang = curLang();
    try {
      const v = await read();
      lastView = v;
      const changed = JSON.stringify(prefs) !== JSON.stringify(v.prefs);
      prefs = v.prefs;
      if (changed) draw(); else syncShortcuts();
      showStatus(v);
    } catch (e) {
      liveStatus.textContent = e.message;
    } finally {
      reading = false;
      if (lang !== curLang()) { relabel(); draw(true); }
    }
  }
  async function toggle() {
    try {
      const r = await fetch('/lab/window', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ action: 'toggle' }) });
      if (!r.ok) throw Error(tr('Window action failed'));
      await refresh();
    } catch (e) { setSaveState(null); status.textContent = e.message; }
  }
  showHide.onclick = toggle;
  follow.onclick = () => save({ skin: 'magpie', theme: 'follow' });
  toggleBtn.onclick = toggle;
  configBtn.onclick = async (e) => {
    const asked = window.scrollOnPurpose?.(e, 3000);
    await show('settings'); setSetTab('general', true); section.open = true;
    if (asked) section.scrollIntoView({ block: 'start', behavior: 'smooth' });
  };
  section.addEventListener('toggle', () => { if (section.open) refresh(); });
  let openBeforeSearch = null;
  document.querySelector('#setQ')?.addEventListener('input', e => {
    if (e.target.value.trim()) { if (openBeforeSearch === null) openBeforeSearch = section.open; section.open = true; }
    else if (openBeforeSearch !== null) { section.open = openBeforeSearch; openBeforeSearch = null; }
  });
  await refresh();
  setInterval(() => { if (document.visibilityState === 'visible' && !document.querySelector('#setPage-general').hidden) refresh(); }, 1000);
  window.magpieSidebarSettings = { refresh, save };
})();