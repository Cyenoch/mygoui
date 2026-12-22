# Headless 0.6 与 Base UI 的行为对照

按 Base UI React 1.10.0 的 39 个组件和 4 个工具逐项核对 [Headless 源码](../headless/)。用法见 [Headless 指南](headless.md)。范围限于无样式层，UIArc 是首个正式样式包。表中列出影响接入的行为差异，原生替代有时只能满足部分需求。

[模块声明](../go.mod) 为 Go 1.27.3、MyGo v1.0.0-beta.14、MyGoStack v0.6.0。以下实测使用 Go 1.27.3、macOS arm64 和 MyGo `ui.Tester`。无障碍读数来自测试器的语义树，未验证系统读屏器、真机触控或浏览器布局。

## 四组可复现的边界行为

| 操作 | 实测结果 | 原因与影响 |
| --- | --- | --- |
| 对 [Checkbox、Switch、RadioGroup 的单选项](../headless/controls.go) 分别设置 `Element.ReadOnly(true)`，初值为 false，点击后读取 `AccessNamed` | 三者的值都变为 true，`ReadOnly` 都为 false | MyGo 的 `ui/access_props.go` 只设置无障碍元数据，`ui/access.go` 的 `toldReadOnly` 让内置控件自行决定只读状态。该设置不拦截激活。单选探针设置在选项上，未测组根。 |
| [Select](../headless/picker_select.go) 的整数值为 0，选项含 0，给 `Value` 传入数字格式化函数和占位文案 `Empty` | **已修复**。`IsSelected(0)` 为 true，触发器显示 `0` | `Value` 会格式化类型零值。格式化函数为空或返回空字符串时才显示占位文案。需要区分未选与 0 时可用独立的未选键。 |
| 已构建弹层的 [SelectMultiple](../headless/picker_select.go) 初始关闭，调用 `SetOpen(true)` | 方法返回 false，弹层保持关闭 | MyGo beta.14 的 `SelectBaseMultiple` 持有内部开关信号。通过触发器打开，用 `Open()` 观察，`Close()` 或 `SetOpen(false)` 关闭。需要直接设置打开状态时使用 `ComboboxMultiple`。 |
| [Slider](../headless/display.go) 默认连续模式，范围 0–100，初值 50，水平轨道宽 100 DIP，滑块宽 16 DIP，在中心右侧 3 DIP 按下 | **已修复**。原先按下即跳到约 53，同一探针复测保持 50 | 原先仅中心命中滑块，偏心按下会触发轨道定位。现在整个滑块都能接收按下事件，移动时按相对位移更新。[方向回归测试](../headless/display_test.go) 覆盖水平、局部 RTL 和垂直 RTL，偏心点击均未触发变更或提交。 |

## 选择、按钮与折叠

| 组件 | 可用行为 | 缺口、原因与原生做法 |
| --- | --- | --- |
| Accordion | 独占、多开、至少展开一项，方向键及 Home、End 切换标题焦点 | 每项复用折叠面板，收起会卸载内容，缺少 `keepMounted`。把需保留的状态放在面板外，按可见键顺序同步选择模型。 |
| Button | `ButtonBase` 提供可访问名称和键盘激活，动作由 `OnClick` 提供 | 普通 `Disabled` 会退出焦点顺序，缺少 `focusableWhenDisabled`。工具栏内可用 `Toolbar.Button` 的禁用策略。 |
| Checkbox | 二态及 `TriStateCheckbox` 混合态，混合态激活后选中 | 内置复选框仍会响应点击，见只读实测。只需阻止交互可用 `Disabled`，需保留只读焦点语义时两者不等价。 |
| Checkbox Group | 父项显示部分选中，批量切换可见且启用的子项 | 父项只读取一个选择模型，无法自动推导嵌套父子关系。分层计算各组键集，用 `SyncDisabled` 同步模型并绑定子项禁用状态。 |
| Collapsible | 布尔信号控制触发器与按需挂载的面板 | 关闭时内容离开元素树，缺少浏览器页内查找自动展开。应用搜索可先按数据命中结果设置展开信号。 |
| Radio Group | 共享可比较值，整组一个 Tab 停靠点，方向键改选 | 给单选项加只读元数据仍会改值。需要禁止选择时禁用组，需要仅展示结果时可直接显示当前选项名称。 |
| Switch | 布尔信号、开关角色及选中样式 | `SwitchBase` 的切换动作不受元素只读标记约束。禁用可阻止交互，保留焦点的只读模式仍有缺口。 |
| Toggle | 布尔信号保持按下状态，支持选中样式 | 单个按钮只保存开关值，没有组内值标识。需要按键值管理时使用 `ToggleGroup.Item`。 |
| Toggle Group | 单选、多选、禁止清空、横纵焦点导航，`NoLoop` 可禁用循环 | 使用 MyGoStack 模型协调选择约束，或用 `ToggleSignals` 绑定各项独立开关。独立信号之间需要互斥时应使用单选模型。 |

## 输入、表单与选项列表

| 组件 | 可用行为 | 缺口、原因与原生做法 |
| --- | --- | --- |
| Autocomplete | 自由文本、补全预览、分组、模糊过滤、结果上限及外部结果 | 候选项按一维顺序导航，缺少 `grid` 的行列移动。窄屏可用单列 `Inline`，大数据集可在外部过滤后限制结果数。 |
| Combobox | 单选或多选，查询与选择分离，支持标签移除、退格和异步结果更新 | 候选项由视图逐项构建，未集成虚拟列表。用 `ExternalFilter` 控制结果窗口并保留已选项标签，限制数量与完整列表虚拟滚动有差异。 |
| Field | 关联名称、多个描述、错误与失效状态，离开字段触发失焦校验 | 绑定以一个控件和焦点目标为单位，缺少自动识别复合输入内部焦点的机制。用 `Control(otp.Root, first.Element)` 指定出错后聚焦的位置。 |
| Fieldset | 具名分组、图例、根节点禁用向下生效 | 图例取构造时的字符串。MyGo 在组上用 `LabelledBy` 会把名称转给首个后代控件，故组名用 `Label`。自定义图例时同步维护组名。 |
| Form | MyGoStack 校验、首错聚焦、提交期间禁用、卸载取消任务 | 原生树没有 HTML 表单序列化和隐式提交。准备阶段读取字段值，返回后台操作，将编辑器 `OnSubmit` 接到 `SubmitForm`。 |
| Input | 单行编辑、选区、输入法、剪贴板及编辑器只读 | 构造函数要求非空字符串信号，没有独立的 `defaultValue` 模式。用初值创建信号，调用编辑器自身的 `ReadOnly` 控制编辑。 |
| Listbox（预览） | 单选、多选、Shift 范围、焦点即选、分组及按键匹配 | 快速匹配按 ASCII 键处理，中文检索可用带输入框的 Combobox。修饰键多选时显式设置 `Multiselectable`，让语义树反映多选能力。 |
| Number Field | 文本草稿、步进、拖动、可选滚轮、范围及提交回调 | 值信号是 `float64`，不能直接表达空值。编辑期保留文本草稿，需持久区分空值时用字符串字段。地区格式通过 `Format`、`Parse` 成对提供。 |
| OTP Field | 分格输入、粘贴分发、掩码、字符校验、归一化和完成通知 | 完成回调没有表单提交目标，缺少 `autoSubmit`。需要自动提交时在 `OnComplete` 调用表单提交入口。 |
| Password Field（预览） | 显隐切换与输入框互相关联，支持当前或新密码自动填充，显示明文时关闭填充 | 显隐由独立信号管理，表单重置不会自动收起明文。传入外部 `revealed`，重置时一并设为 false。 |
| Select | 单选可外控开关，多选保留弹层，支持分组、清空及选中标记 | 多选的程序化打开受 MyGo 内置开关限制，见上方实测。 |

## 菜单与导航

| 组件 | 可用行为 | 缺口、原因与原生做法 |
| --- | --- | --- |
| Context Menu | 次键、macOS Control 点击、菜单键或 Shift+F10，支持子菜单 | 触发交给 `ContextMenuBase`，封装未单独识别触屏长按。触屏可提供可见的 `Menu` 按钮复用菜单动作。 |
| Menu | 自建或复用触发器，动作、链接、单选、复选、分组和子菜单 | MyGo 菜单项激活默认关闭，连续勾选需显式调用 `KeepOpen`。菜单没有过滤输入部件，可用 Combobox 选择可搜索的值。 |
| Menubar | 同级互斥、悬停切换、横纵方向键、可关闭循环 | `MenubarOptions` 没有 `modal` 选项，协调范围是窗口内的菜单触发器。需要模态确认时由菜单动作打开 Dialog。 |
| Navigation Menu | 延迟悬停、嵌套、键盘导航及链接动作 | 活动键的零值代表关闭，无法同时标识有效页面。使用非零键，在 `Link` 回调中导航并用 `Current(ui.CurrentPage)` 标示当前页。 |
| Tabs | 按索引自动激活，页签关联具名面板，隐藏时保留局部状态 | `TabsBase` 封装未提供手动激活选项，`Panel` 通过 `Hidden` 隐藏。重内容可在面板内用 `ui.Show` 按需挂载。 |
| Toolbar | 单个 Tab 停靠点，按钮、链接、开关、输入框与分组，支持禁止循环 | `NoLoop` 按注册项确定边界，任意自定义子节点不会自动加入。用 `Item` 注册，组合菜单时把完整的 `ToolbarAction` 传给 `MenuOn` 以保留禁用策略。 |

## 对话框、浮层与通知

| 组件 | 可用行为 | 缺口、原因与原生做法 |
| --- | --- | --- |
| Alert Dialog | 警示对话框角色，阻止外部点击关闭，可配置 Escape | 触发器没有独立的 `payload` 参数。多个动作共用确认框时先保存目标对象，再设置打开信号。 |
| Dialog | 模态与非模态、嵌套、标题、描述、焦点恢复及可取消的开关请求 | `OnOpenChange` 发生在请求阶段，缺少动画结束的 `onOpenChangeComplete`。业务状态读开关信号，元素的过渡状态可用 `Transitioning()` 逐帧观察。 |
| Drawer | 四向滑动、速度判定、吸附点和逐级吸附，`SwipeArea` 指定滑开区域 | 关闭手势绑定整个弹层，未提供内层滚动到边缘后的自动接管。手势冲突时可用 `DisableSwipe` 配合关闭按钮，软键盘留白由宿主布局处理。 |
| Popover | 指定锚点、模态、悬停延迟、可取消开关和实际放置结果 | `Attach` 接收具体元素，没有按触发器 ID 自动切换锚点的句柄。按触发器绑定锚点，用共享活动键协调开关。 |
| Preview Card | 悬停或聚焦预览、延迟和指针移入面板时的保护区域 | `OnOpenChange` 观察已经变化的状态，无法取消本次变化。需要事前拦截时可改用带取消回调的 Popover。 |
| Toast | 窗口级通知、可展开堆叠、动作、超时及可选滑动关闭 | `ToastViewport` 复用 MyGo 队列，最多同时显示三条，未暴露 `limit`。应用可在 `AddToast` 前合并重复消息，用 `CloseToast` 主动关闭。 |
| Tooltip | 自定义内容、延迟、跟随指针轴及受控开关 | 受控层使用 `IgnoreInput(true)`，不能承载可点击操作。交互内容用 Popover。非受控模式需提供子内容才能覆盖 MyGo 默认外观。 |

## 展示与范围控件

| 组件 | 可用行为 | 缺口、原因与原生做法 |
| --- | --- | --- |
| Avatar | 图片状态、保持挂载和延迟备用内容 | 状态来自调用方的 `ImageStatus`，部件不负责加载并回报网络结果。把图片加载结果写入信号，给根节点提供可访问名称。 |
| Meter | 上下限、比例、显示值、读屏值及计量角色 | 默认按范围计算取整百分比，没有 `locale` 参数。用 `Format` 输出本地化单位，用 `ValueText` 提供完整读法。 |
| Progress | 进行中、完成、不确定三态，支持独立读屏文本 | 无原生 `locale` 配置，用 `Format` 和 `ValueText`。未知总量传 nil 读取器或 NaN，指示器动效由样式层提供。 |
| Scroll Area | 视口、内容、双轴溢出距离和阈值、可拖动滚动条及交角 | 原生树没有 CSS 边缘距离变量。`ScrollFade` 根据溢出距离和视口大小控制渐隐，`FadeScrollEdges` 也可用于列表和网格。 |
| Separator | 横纵方向及分隔符角色 | 方向只描述语义，无样式节点没有可见线条尺寸。按容器布局设置长轴伸展和短轴厚度。 |
| Slider | 单滑块支持横纵方向、步进、键盘、拖动及提交。水平双滑块 [RangeSlider](../headless/range_slider.go) 支持防交叉、重合时按拖动方向分离、RTL 和键盘 | 双滑块绑定两个数值信号，允许两端相等，未提供最小间距、自定义碰撞策略或任意数量的滑块。 |

## 四个工具

| 工具 | 原生对应 | 差异与原因 |
| --- | --- | --- |
| Direction Provider | 构建子节点前设置 `Element.Direction`，在当前上下文读取方向 | 方向按原生父节点继承。事件处理时要在控件所属上下文解析方向，水平导航和逻辑边距随之调整。 |
| useRender | 部件构造函数、`Children` 和元素引用 | 原生视图没有 React 元素克隆或 ref 转发。直接组合子节点，保留部件引用用于聚焦和测量。 |
| mergeProps | 顺序应用样式，按事件类型组合回调 | MyGo 没有统一的属性合并规则。`OnChange` 追加，`OnKey` 后注册先执行并可返回 true 消费按键，`OnClick` 会替换已有激活动作。观察编辑用 `OnChange`。 |
| CSP Provider | Web 宿主管理内容安全策略和 nonce | 原生元素树不生成 React 内联脚本或样式标签。WASM 页面涉及的脚本与样式策略在宿主页面配置。 |
