package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"tdl-gui/internal/cmdgen"
	"tdl-gui/internal/i18n"
	"tdl-gui/internal/store"
)

// exportTypeKeys 是导出类型单选项的翻译键（映射 cmdgen.ExportType*）。
// 数组顺序即协议：索引 0=time 1=id 2=last；与 cmdgen 常量的对应关系集中在
// exportTypeValueFromIndex / exportTypeIndexFromValue 两个函数中。
var exportTypeKeys = []string{"按时间（time）", "按消息 ID（id）", "最近 N 条（last）"}

// 导出消息类型过滤模式（索引即协议：0=预设，1=表达式）。
const (
	exportFilterModePreset = 0
	exportFilterModeExpr   = 1
)

func exportFilterModeOptions() []string {
	return []string{i18n.T("预设"), i18n.T("表达式")}
}

func exportFilterModeLabelAt(i int) string {
	if i == exportFilterModeExpr {
		return i18n.T("表达式")
	}
	return i18n.T("预设")
}

type exportExtGroup struct {
	title string
	exts  []string
}

func exportPresetExtGroups() []exportExtGroup {
	return []exportExtGroup{
		{title: i18n.T("文档"), exts: []string{".docx", ".xlsx", ".pptx", ".pdf", ".txt"}},
		{title: i18n.T("图片"), exts: []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg"}},
		{title: i18n.T("视频"), exts: []string{".mp4", ".mov", ".mkv"}},
		{title: i18n.T("音频"), exts: []string{".mp3", ".flac", ".wav", ".m4a"}},
		{title: i18n.T("压缩包"), exts: []string{".zip", ".rar", ".7z"}},
	}
}

// exportTypeOptions 返回当前语言下的导出类型选项文本。
func exportTypeOptions() []string {
	out := make([]string, 0, len(exportTypeKeys))
	for _, k := range exportTypeKeys {
		out = append(out, i18n.T(k))
	}
	return out
}

// exportTypeLabelAt 返回某个索引对应的显示文本（用于按值回显）。
func exportTypeLabelAt(i int) string {
	if i < 0 || i >= len(exportTypeKeys) {
		i = 0
	}
	return i18n.T(exportTypeKeys[i])
}

// exportTypeIndexFromOptions 在当前选项列表中反查选中项索引。
// 比较对象是控件自身的 Options（同一语言下的同一份文本），故不受翻译影响；
// 禁止改为与包级硬编码文本数组比较（那会随语言变化而错位）。
func exportTypeIndexFromOptions(options []string, selected string) int {
	for i, o := range options {
		if o == selected {
			return i
		}
	}
	return 0
}

// exportTypeValueFromIndex 把 radio 选中索引转为 cmdgen 导出类型值。
func exportTypeValueFromIndex(i int) string {
	switch i {
	case 1:
		return cmdgen.ExportTypeID
	case 2:
		return cmdgen.ExportTypeLast
	}
	return cmdgen.ExportTypeTime
}

// exportTypeIndexFromValue 把 cmdgen 导出类型值转为 radio 选中索引。
func exportTypeIndexFromValue(v string) int {
	switch v {
	case cmdgen.ExportTypeID:
		return 1
	case cmdgen.ExportTypeLast:
		return 2
	}
	return 0
}

func exportRangePlaceholder(v string) string {
	switch v {
	case cmdgen.ExportTypeID:
		return i18n.T("起,止消息 ID，如 100,200（留空 = 全部）")
	case cmdgen.ExportTypeLast:
		return i18n.T("数量 N，如 100")
	}
	return i18n.T("起,止 Unix 时间戳，如 1700000000,1700086400（留空 = 全部）")
}

type exportPage struct {
	ctx  *pageCtx
	view fyne.CanvasObject

	chatEntry  *widget.Entry
	topicEntry *widget.Entry
	replyEntry *widget.Entry

	outputEntry *widget.Entry
	outputBtn   *widget.Button

	typeRadio        *widget.RadioGroup
	rangeEntry       *widget.Entry
	filterModeRadio  *widget.RadioGroup
	presetAddBtn     *widget.Button
	presetClearBtn   *widget.Button
	presetSummaryLbl *widget.Label
	presetBox        *fyne.Container
	filterEntry      *widget.Entry
	filterBox        *fyne.Container
	selectedExts     []string // 仅当次会话生效，不持久化

	withContentCheck *widget.Check
	allCheck         *widget.Check
	rawCheck         *widget.Check

	startBtn  *widget.Button
	startHint *canvas.Text
}

func newExportPage(ctx *pageCtx) *exportPage {
	p := &exportPage{ctx: ctx}
	st := ctx.st

	// 目标聊天/话题/回复/输出/类型/范围/过滤属"任务目标范围"：不持久化，启动时为空/默认
	p.chatEntry = widget.NewEntry()
	p.chatEntry.SetPlaceHolder(i18n.T("聊天 ID/域名/链接（留空 = 收藏夹）"))
	p.chatEntry.SetText("")

	p.topicEntry = widget.NewEntry()
	p.topicEntry.SetPlaceHolder(i18n.T("话题 ID（可选）"))
	positiveIntEntry(p.topicEntry)
	p.topicEntry.SetText("")

	p.replyEntry = widget.NewEntry()
	p.replyEntry.SetPlaceHolder(i18n.T("评论区帖子 ID（可选）"))
	positiveIntEntry(p.replyEntry)
	p.replyEntry.SetText("")

	p.outputEntry = newReadOnlyEntry()
	p.outputEntry.SetText(cmdgen.DefaultExportOutput)
	p.outputBtn = widget.NewButton(i18n.T("另存为…"), nil)

	p.typeRadio = widget.NewRadioGroup(exportTypeOptions(), nil)
	p.typeRadio.Horizontal = true
	p.typeRadio.SetSelected(exportTypeLabelAt(exportTypeIndexFromValue(cmdgen.DefaultExportType)))

	p.rangeEntry = widget.NewEntry()
	p.rangeEntry.SetText("")
	p.rangeEntry.SetPlaceHolder(exportRangePlaceholder(cmdgen.DefaultExportType))
	p.rangeEntry.Validator = func(s string) error { return cmdgen.ValidateRange(s) }

	p.filterModeRadio = widget.NewRadioGroup(exportFilterModeOptions(), nil)
	p.filterModeRadio.Horizontal = true
	p.filterModeRadio.SetSelected(exportFilterModeLabelAt(exportFilterModePreset))

	p.presetAddBtn = widget.NewButton(i18n.T("添加"), nil)
	p.presetClearBtn = widget.NewButton(i18n.T("清空"), nil)
	p.presetSummaryLbl = widget.NewLabel("")
	p.presetSummaryLbl.Wrapping = fyne.TextWrapWord
	p.updatePresetSummary()
	p.presetBox = container.NewVBox(
		container.NewHBox(p.presetAddBtn, p.presetClearBtn),
		p.presetSummaryLbl,
	)

	p.filterEntry = widget.NewEntry()
	p.filterEntry.SetPlaceHolder(i18n.T(`如 Views>200 && Media.Name endsWith '.zip'（留空 = 匹配全部）`))
	p.filterEntry.SetText("")

	p.filterBox = container.NewVBox(p.filterModeRadio, p.presetBox, p.filterEntry)
	p.syncFilterModeUI()

	p.withContentCheck = widget.NewCheck(i18n.T("附带消息内容（--with-content）"), nil)
	p.withContentCheck.SetChecked(st.Bool(store.KeyExportWithContent, false))
	p.allCheck = widget.NewCheck(i18n.T("导出全部消息（含非媒体，--all）"), nil)
	p.allCheck.SetChecked(st.Bool(store.KeyExportAll, false))
	p.rawCheck = widget.NewCheck(i18n.T("导出原始 MTProto 结构（--raw，调试用）"), nil)
	p.rawCheck.SetChecked(st.Bool(store.KeyExportRaw, false))

	p.startBtn = widget.NewButton(i18n.T("开始"), nil)
	p.startBtn.Importance = widget.HighImportance
	p.startHint = newRedHint()

	// ---- 事件绑定（目标范围字段不持久化，仅做界面联动）----
	p.chatEntry.OnChanged = func(s string) {}
	p.topicEntry.OnChanged = func(s string) {
		p.refresh()
	}
	p.replyEntry.OnChanged = func(s string) {
		p.refresh()
	}
	p.outputBtn.OnTapped = func() {
		pickSaveFile(ctx.win, cmdgen.DefaultExportOutput, func(path string) {
			p.outputEntry.SetText(path)
		})
	}
	p.typeRadio.OnChanged = func(label string) {
		// 索引即协议：不得用显示文本直接匹配 cmdgen 常量（翻译后文本随语言变化）
		i := exportTypeIndexFromOptions(p.typeRadio.Options, p.typeRadio.Selected)
		p.rangeEntry.SetPlaceHolder(exportRangePlaceholder(exportTypeValueFromIndex(i)))
	}
	p.rangeEntry.OnChanged = func(s string) {
		p.refresh()
	}
	p.filterModeRadio.OnChanged = func(label string) {
		p.syncFilterModeUI()
		p.refresh()
	}
	p.presetAddBtn.OnTapped = func() {
		p.openPresetDialog()
	}
	p.presetClearBtn.OnTapped = func() {
		p.selectedExts = nil
		p.updatePresetSummary()
		p.refresh()
	}
	p.filterEntry.OnChanged = func(s string) {}
	p.withContentCheck.OnChanged = func(v bool) { st.SetBool(store.KeyExportWithContent, v) }
	p.allCheck.OnChanged = func(v bool) { st.SetBool(store.KeyExportAll, v) }
	p.rawCheck.OnChanged = func(v bool) { st.SetBool(store.KeyExportRaw, v) }
	p.startBtn.OnTapped = func() { p.onStart() }

	// ---- 布局 ----
	outputBox := container.NewBorder(nil, nil, nil, p.outputBtn, p.outputEntry)

	form := newForm(
		widget.NewFormItem(i18n.T("目标聊天"), p.chatEntry),
		widget.NewFormItem(i18n.T("话题 ID"), p.topicEntry),
		widget.NewFormItem(i18n.T("评论区帖子 ID"), p.replyEntry),
		widget.NewFormItem(i18n.T("输出文件"), outputBox),
		widget.NewFormItem(i18n.T("导出类型"), p.typeRadio),
		widget.NewFormItem(i18n.T("范围"), p.rangeEntry),
		widget.NewFormItem(i18n.T("消息类型过滤"), p.filterBox),
		widget.NewFormItem(i18n.T("附加选项"), container.NewVBox(
			p.withContentCheck,
			p.allCheck,
			p.rawCheck,
		)),
	)

	content := container.NewBorder(
		nil,
		newTaskRow(p.startBtn, p.startHint),
		nil, nil,
		container.NewVScroll(form),
	)

	p.view = content
	p.refresh()
	return p
}

// toPage 组装为导航页。
func (p *exportPage) toPage() *Page {
	return &Page{
		Name: i18n.T("导出消息"),
		View: p.view,
		Controls: []fyne.Disableable{
			p.chatEntry, p.topicEntry, p.replyEntry,
			p.outputEntry, p.outputBtn,
			p.typeRadio, p.rangeEntry,
			p.filterModeRadio, p.presetAddBtn, p.presetClearBtn, p.filterEntry,
			p.withContentCheck, p.allCheck, p.rawCheck,
			p.startBtn,
		},
		Refresh: p.refresh,
	}
}

func (p *exportPage) filterModeIndex() int {
	return exportTypeIndexFromOptions(p.filterModeRadio.Options, p.filterModeRadio.Selected)
}

func (p *exportPage) syncFilterModeUI() {
	if p.filterModeIndex() == exportFilterModeExpr {
		p.presetBox.Hide()
		p.filterEntry.Show()
	} else {
		p.presetBox.Show()
		p.filterEntry.Hide()
	}
	if p.filterBox != nil {
		p.filterBox.Refresh()
	}
}

func (p *exportPage) updatePresetSummary() {
	if len(p.selectedExts) == 0 {
		p.presetSummaryLbl.SetText(i18n.T("未选择（匹配全部）"))
		return
	}
	p.presetSummaryLbl.SetText(i18n.Tf("已选 {{.n}} 项：{{.exts}}", map[string]any{
		"n":    len(p.selectedExts),
		"exts": strings.Join(p.selectedExts, ", "),
	}))
}

func (p *exportPage) openPresetDialog() {
	if p.ctx.ctrl != nil && p.ctx.ctrl.Running() {
		return
	}
	draft := make(map[string]bool, len(p.selectedExts))
	for _, ext := range p.selectedExts {
		draft[ext] = true
	}

	groups := exportPresetExtGroups()
	var allChecks []*widget.Check
	groupsBox := container.NewVBox()
	for _, g := range groups {
		title := widget.NewLabelWithStyle(g.title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		checks := make([]fyne.CanvasObject, 0, len(g.exts))
		for _, ext := range g.exts {
			ext := ext
			chk := widget.NewCheck(ext, func(checked bool) {
				draft[ext] = checked
			})
			chk.SetChecked(draft[ext])
			allChecks = append(allChecks, chk)
			checks = append(checks, chk)
		}
		groupsBox.Add(title)
		groupsBox.Add(container.NewGridWithColumns(4, checks...))
	}

	selectAllBtn := widget.NewButton(i18n.T("全选"), func() {
		for _, chk := range allChecks {
			chk.SetChecked(true)
		}
	})
	clearAllBtn := widget.NewButton(i18n.T("清空"), func() {
		for _, chk := range allChecks {
			chk.SetChecked(false)
		}
	})

	body := container.NewBorder(
		container.NewVBox(container.NewHBox(selectAllBtn, clearAllBtn), widget.NewSeparator()),
		nil, nil, nil,
		container.NewVScroll(groupsBox),
	)

	d := dialog.NewCustomConfirm(
		i18n.T("选择文件类型"),
		i18n.T("确定"),
		i18n.T("取消"),
		body,
		func(ok bool) {
			if !ok {
				return
			}
			var next []string
			for _, g := range groups {
				for _, ext := range g.exts {
					if draft[ext] {
						next = append(next, ext)
					}
				}
			}
			p.selectedExts = next
			p.updatePresetSummary()
			p.refresh()
		},
		p.ctx.win,
	)
	// Fyne v2.8.1 要求先 Show 再 Resize，避免未创建弹窗对象时解引用空指针。
	d.Show()
	d.Resize(fyne.NewSize(480, 440))
}

func (p *exportPage) refresh() {
	if p.startBtn == nil {
		return
	}
	p.outputEntry.Disable() // 只读：仅可通过 [另存为] 修改
	if len(p.selectedExts) == 0 {
		p.presetClearBtn.Disable()
	} else {
		p.presetClearBtn.Enable()
	}

	// 校验与实际执行同一来源：任何会使 BuildExport 失败的输入都禁用 [开始] 并给出原因
	reason := ""
	if _, err := p.collect(); err != nil {
		p.startBtn.Disable()
		reason = firstLine(err)
	} else {
		p.startBtn.Enable()
	}
	setRedHint(p.startHint, reason)
}

// collect 收集表单并拼装命令行（refresh 与执行共用同一校验来源）。
func (p *exportPage) collect() ([]string, error) {
	filter := ""
	if p.filterModeIndex() == exportFilterModeExpr {
		filter = p.filterEntry.Text
	} else {
		filter = cmdgen.BuildExportExtFilter(p.selectedExts)
	}
	e := cmdgen.ExportArgs{
		Chat:        strings.TrimSpace(p.chatEntry.Text),
		Topic:       strings.TrimSpace(p.topicEntry.Text),
		Reply:       strings.TrimSpace(p.replyEntry.Text),
		Output:      strings.TrimSpace(p.outputEntry.Text),
		Type:        exportTypeValueFromIndex(exportTypeIndexFromOptions(p.typeRadio.Options, p.typeRadio.Selected)),
		Range:       strings.TrimSpace(p.rangeEntry.Text),
		Filter:      filter,
		WithContent: p.withContentCheck.Checked,
		All:         p.allCheck.Checked,
		Raw:         p.rawCheck.Checked,
	}
	return cmdgen.BuildExport(p.ctx.global(), e)
}

func (p *exportPage) onStart() {
	args, err := p.collect()
	if err != nil {
		dialog.ShowError(err, p.ctx.win)
		return
	}
	tp := p.ctx.tdlPath()
	p.ctx.ctrl.Launch(tp, args, cmdgen.EchoString(tp, args), p.startBtn, p.resetStart)
}

func (p *exportPage) resetStart() {
	p.startBtn.SetText(i18n.T("开始"))
	p.startBtn.Importance = widget.HighImportance
	p.startBtn.OnTapped = func() { p.onStart() }
	p.startBtn.Refresh()
}
