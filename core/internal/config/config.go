// Package config 加载 sbx 配置。四层：内置默认值 → ~/.sbx/config.toml →
// <repo>/.sbx/sandbox.toml → ~/.sbx/workspaces/<ws>.toml（design §9.1、ADR 0009）。
// 标量后者覆盖前者，列表取并集；每个字段的来源记在 Loaded.Sources 里（sbx config show）。
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"sandx/internal/isolation"
	"sandx/internal/projectmemory"
)

type Network struct {
	Upstream string   `toml:"upstream"`
	Proxy    string   `toml:"proxy"`
	Mode     string   `toml:"mode"`
	CloudMCP bool     `toml:"cloud_mcp"`
	Allow    []string `toml:"allow"`
}

type Resources struct {
	CPUs   float64 `toml:"cpus"`
	Memory string  `toml:"memory"`
	Pids   int     `toml:"pids"`
}

type Deps struct {
	Mask []string `toml:"mask"`
}

// Prep 是前置依赖的固化（M4-6、boundary.md §2）：在宿主机上 docker build 出一个镜像，
// 内容播种进 Task 的 volume。构建期有网有凭据，Task 容器一行私有网络配置都不需要。
type Prep struct {
	File    string   `toml:"file"`    // 相对仓库根，默认 .sbx/prep.Dockerfile
	Watch   []string `toml:"watch"`   // 参与 tag 哈希的文件（go.mod、package-lock.json……）
	Secrets []string `toml:"secrets"` // BuildKit secret 的 **id**，没有值，可以进仓库
	OnDrift string   `toml:"on_drift"`
	// Secret 把 id 映射到宿主机上的文件路径。只能写在全局层或工作区层——
	// 项目层整棵 prep.secret 子树都被红线挡住。
	Secret map[string]string `toml:"secret"`
}

// Git 控制对宿主机仓库元数据的保护（M4-1、ADR 0019）。
type Git struct {
	// Protect 为 true 时把 .git/hooks 和 .git/config 以只读挂进容器。
	// 关掉等于回到 ADR 0003 的原始风险：容器里写一个 pre-commit hook，
	// 下次在宿主机上 git commit 就执行它。这是个安全开关，项目层不得设置。
	Protect bool `toml:"protect"`
}

// MemoryBytes 把 resources.memory（3g / 512m / 1024）换成字节数。
// 格式由 Validate 保证，这里解析不出来就返回 0，调用方按"算不出来"处理。
func (r Resources) MemoryBytes() int64 {
	m := strings.TrimSpace(r.Memory)
	if m == "" {
		return 0
	}
	unit := int64(1)
	switch last := m[len(m)-1]; last {
	case 'b', 'B':
		m = m[:len(m)-1]
	case 'k', 'K':
		unit, m = 1<<10, m[:len(m)-1]
	case 'm', 'M':
		unit, m = 1<<20, m[:len(m)-1]
	case 'g', 'G':
		unit, m = 1<<30, m[:len(m)-1]
	}
	v, err := strconv.ParseFloat(m, 64)
	if err != nil || v <= 0 {
		return 0
	}
	return int64(v * float64(unit))
}

type Agent struct {
	Version string `toml:"version"`
	// Disabled omits this agent from newly built runtime images.
	Disabled bool `toml:"disabled"`
	// APIKeyEnv / APIKeyFile 二选一，配了就优先于订阅登录（design §7.1）。
	// 这两个键只能写在全局层或工作区层——项目层的红线会拦住它们（M2-2）。
	APIKeyEnv  string `toml:"api_key_env"`
	APIKeyFile string `toml:"api_key_file"`
}

// MemoryExtraction bounds explicitly enabled host-side model post-processing.
type MemoryExtraction struct {
	Auto            bool   `toml:"auto"`
	Model           string `toml:"model"`
	TimeoutSeconds  int    `toml:"timeout_seconds"`
	MaxOutputTokens int    `toml:"max_output_tokens"`
	MaxCalls        int    `toml:"max_calls"`
}

// ProjectMemory is trusted host configuration; repositories cannot select a knowledge store.
type ProjectMemory struct {
	Capture  bool              `toml:"capture"` // current Codex session can contribute personal project memory
	Recall   bool              `toml:"recall"`  // opt-in runtime read-only MCP recall
	Extract  MemoryExtraction  `toml:"extract"`
	Mode     string            `toml:"mode"`
	Project  string            `toml:"project"`
	Snapshot string            `toml:"snapshot"`
	Paths    []string          `toml:"paths"`
	Tags     []string          `toml:"tags"`
	Query    string            `toml:"query"`
	Facts    map[string]string `toml:"facts"`
	Watch    []string          `toml:"watch"`
}

type Config struct {
	Memory       ProjectMemory    `toml:"memory"`
	Isolation    isolation.Policy `toml:"isolation"`
	DefaultAgent string           `toml:"default_agent"`
	Profile      string           `toml:"profile"`
	// Image 直接指定一个现成镜像当底，覆盖 profile（M3-2、design §5.2）。
	// design 原来写的是 profile.image，但 profile 是标量，TOML 里没法再当表用，
	// 所以单开一个顶层键。
	Image      string `toml:"image"`
	MaxRunning int    `toml:"max_running"`
	// OnIdle / OnExit 是在容器里执行的通知命令（M3-10、design §7.2）。
	// 它们只能写在全局层或工作区层——项目层的红线会拦住（跟着仓库走的配置
	// 不该决定沙箱里执行什么命令）。
	OnIdle         string    `toml:"on_idle"`
	OnExit         string    `toml:"on_exit"`
	NotifyThrottle int       `toml:"notify_throttle"` // 秒；两次同类通知的最小间隔
	Network        Network   `toml:"network"`
	Resources      Resources `toml:"resources"`
	Deps           Deps      `toml:"deps"`
	Git            Git       `toml:"git"`
	Prep           Prep      `toml:"prep"`
	// Env 是额外注入 Task 容器的环境变量。prep 的 /sbx/prep.json 也往这里并（M4-15）。
	Env      map[string]string `toml:"env"`
	Services []Service         `toml:"services"`
	// Forward 只能来自全局层或工作区层（boundary.md §3.3.2）。
	Forward []Forward        `toml:"forward"`
	Agents  map[string]Agent `toml:"agents"`
}

// profileMasks 是各 Profile 默认要遮盖的依赖目录（M3-5、ADR 0008）。
// 这些目录在容器里各挂一个独立 volume 盖住，装依赖不会落到宿主机的 worktree 里。
var profileMasks = map[string][]string{
	"web-go":  {"node_modules", ".next"},
	"py-rust": {".venv", "target"},
}

// ProfileMasks 返回某个 Profile 的默认遮盖项；不认识的 Profile 退回通用的一条。
func ProfileMasks(profile string) []string {
	if m, ok := profileMasks[profile]; ok {
		return append([]string(nil), m...)
	}
	return []string{"node_modules"}
}

// Default 返回内置默认值（ADR 0012 修订后的 B 方案）。
func Default() Config {
	return Config{
		Memory:       ProjectMemory{Extract: MemoryExtraction{TimeoutSeconds: 90, MaxOutputTokens: 2048, MaxCalls: 2}},
		Isolation:    isolation.Policy{Boundary: isolation.DedicatedDaemon},
		DefaultAgent: "claude",
		Profile:      "web-go",
		MaxRunning:   3,
		// Notification 是"等人处理"时反复触发的事件，不节流会刷屏
		NotifyThrottle: 600,
		// 默认不拦截出网（2026-10-08 决定，ADR 0005 修订）：白名单改成按需开启，
		// 写 network.mode = "allowlist" 或 sbx run --net allowlist 才生效。
		Network:   Network{Proxy: "shared", Mode: "open"},
		Resources: Resources{CPUs: 2, Memory: "3g", Pids: 1024},
		Deps:      Deps{Mask: ProfileMasks("web-go")},
		Git:       Git{Protect: true},
		// on_drift 默认只提醒不构建：自动构建意味着每次 sbx run 都可能悄悄连内网，
		// 边界就糊了（boundary.md §2.6）。
		Prep:   Prep{File: ".sbx/prep.Dockerfile", OnDrift: "warn"},
		Agents: map[string]Agent{"claude": {Version: "latest"}},
	}
}

// Load 读取 path 并覆盖到默认值上。文件不存在时返回默认值。
// 未知字段以 warnings 返回，不报错。
func Load(path string) (cfg Config, warnings []string, err error) {
	cfg = Default()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return cfg, nil, nil
	}
	if err != nil {
		return cfg, nil, err
	}
	return parse(string(data), path, cfg)
}

func parse(data, src string, base Config) (Config, []string, error) {
	cfg := base
	md, err := toml.Decode(data, &cfg)
	if err != nil {
		return base, nil, fmt.Errorf("%s: %w", src, err)
	}
	var warnings []string
	for _, k := range md.Undecoded() {
		warnings = append(warnings, fmt.Sprintf("%s: unknown field %s (ignored)", src, k.String()))
	}
	if err := cfg.Validate(); err != nil {
		return base, warnings, fmt.Errorf("%s: %w", src, err)
	}
	return cfg, warnings, nil
}

var memRe = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?[bkmgBKMG]?$`)

// FieldError 带上出错字段的点号 key，这样合并配置时能回答"这个值是哪一层给的"。
type FieldError struct {
	Key string
	Msg string
}

func (e *FieldError) Error() string { return e.Msg }

func fieldf(key, format string, args ...any) error {
	return &FieldError{Key: key, Msg: fmt.Sprintf(format, args...)}
}

func (c Config) Validate() error {
	e := c.Memory.Extract
	if e.TimeoutSeconds < 1 || e.TimeoutSeconds > 300 || e.MaxOutputTokens < 256 || e.MaxOutputTokens > 8192 || e.MaxCalls < 1 || e.MaxCalls > 3 {
		return fieldf("memory.extract", "memory.extract limits: timeout_seconds 1-300, max_output_tokens 256-8192, max_calls 1-3")
	}
	if e.Auto && (c.Memory.Mode != "managed" || strings.TrimSpace(e.Model) == "") {
		return fieldf("memory.extract.auto", "automatic extraction requires managed memory and an explicit model")
	}

	switch c.Memory.Mode {
	case "", "native", "managed", "off":
	default:
		return fieldf("memory.mode", "memory.mode must be native, managed or off")
	}
	if c.Memory.Capture && (c.Memory.Mode != "managed" || e.Auto) {
		return fieldf("memory.capture", "memory.capture requires managed memory and cannot be combined with memory.extract.auto")
	}
	if c.Memory.Mode != "managed" && (c.Memory.Recall || c.Memory.Project != "" || c.Memory.Snapshot != "" || len(c.Memory.Paths) > 0 || len(c.Memory.Tags) > 0 || c.Memory.Query != "" || len(c.Memory.Facts) > 0 || len(c.Memory.Watch) > 0) {
		return fieldf("memory", "memory.recall/project/snapshot/paths/tags/query/facts/watch require mode = managed")
	}
	if err := (projectmemory.Selection{Query: c.Memory.Query, Facts: c.Memory.Facts}).Validate(); err != nil {
		return fieldf("memory", "%s", err)
	}
	if err := projectmemory.ValidateWatch(c.Memory.Watch); err != nil {
		return fieldf("memory.watch", "%s", err)
	}
	for key := range c.Memory.Facts {
		if strings.HasPrefix(key, "file:") {
			return fieldf("memory.facts", "file facts must be observed via memory.watch")
		}
	}

	if err := c.Isolation.Validate(); err != nil {
		return fieldf("isolation", "%s", err)
	}
	if c.DefaultAgent != "claude" && c.DefaultAgent != "codex" {
		return fieldf("default_agent", "unsupported agent %q (supported: claude, codex)", c.DefaultAgent)
	}
	if c.Agents[c.DefaultAgent].Disabled {
		return fieldf("default_agent", "agent %s is disabled; select an installed agent", c.DefaultAgent)
	}
	if !memRe.MatchString(c.Resources.Memory) {
		return fieldf("resources.memory", "resources.memory is invalid: %q (examples: 3g, 512m)", c.Resources.Memory)
	}
	if c.Resources.CPUs <= 0 {
		return fieldf("resources.cpus", "resources.cpus must be greater than 0")
	}
	if c.Resources.Pids <= 0 {
		return fieldf("resources.pids", "resources.pids must be greater than 0")
	}
	if c.MaxRunning <= 0 {
		return fieldf("max_running", "max_running must be greater than 0")
	}
	if c.NotifyThrottle < 0 {
		return fieldf("notify_throttle", "notify_throttle cannot be negative")
	}
	for name, ag := range c.Agents {
		if ag.APIKeyEnv != "" && ag.APIKeyFile != "" {
			return fieldf("agents."+name+".api_key_env",
				"agents.%s sets both api_key_env and api_key_file; pick one", name)
		}
	}
	switch c.Prep.OnDrift {
	case "warn", "build", "fail":
	default:
		return fieldf("prep.on_drift", "prep.on_drift must be warn, build or fail: %q", c.Prep.OnDrift)
	}
	if err := c.validateSidecars(); err != nil {
		return err
	}
	for _, id := range c.Prep.Secrets {
		if _, ok := c.Prep.Secret[id]; !ok {
			return fieldf("prep.secrets", "prep.secrets lists %q but [prep.secret] has no path for it; add it to ~/.sbx/config.toml", id)
		}
	}
	switch c.Network.Mode {
	case "allowlist", "open":
	default:
		return fieldf("network.mode", "network.mode must be allowlist or open: %q", c.Network.Mode)
	}
	switch c.Network.Proxy {
	case "shared", "dedicated":
	default:
		return fieldf("network.proxy", "network.proxy must be shared or dedicated: %q", c.Network.Proxy)
	}
	if _, _, err := c.Upstream(); err != nil {
		return err
	}
	return nil
}

// Upstream 解析 network.upstream，返回 host 和 port。未配置时 host 为空。
func (c Config) Upstream() (host string, port string, err error) {
	s := strings.TrimSpace(c.Network.Upstream)
	if s == "" {
		return "", "", nil
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" || u.Port() == "" {
		return "", "", fieldf("network.upstream", "network.upstream is invalid: %q (example: http://host.docker.internal:7890)", c.Network.Upstream)
	}
	if u.Scheme != "http" {
		return "", "", fieldf("network.upstream", "network.upstream only supports http upstreams: %q", c.Network.Upstream)
	}
	return u.Hostname(), u.Port(), nil
}

// Secret 返回 prep.secret 的内容，供配置合并逐键处理。
func (c Config) Secret() map[string]string { return c.Prep.Secret }

// ClaudeVersion 返回 agents.claude.version，默认 latest。
func (c Config) ClaudeVersion() string {
	if a, ok := c.Agents["claude"]; ok && a.Version != "" {
		return a.Version
	}
	return "latest"
}

// CodexVersion pins the Codex npm package used by the agent image.
func (c Config) CodexVersion() string {
	if a, ok := c.Agents["codex"]; ok && a.Version != "" {
		return a.Version
	}
	return "latest"
}

// String 以 TOML 形式输出生效配置（--verbose 用）。
func (c Config) String() string {
	var b strings.Builder
	toml.NewEncoder(&b).Encode(c)
	return b.String()
}
