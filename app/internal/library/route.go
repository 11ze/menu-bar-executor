package library

import (
	"strings"

	"menubar-executor/internal/config"
)

type RouteKind uint8

const (
	RouteAll RouteKind = iota
	RouteUngrouped
	RouteGroup
	RouteHistory
	RouteSettings
)

type Route struct {
	Kind  RouteKind
	Group string
}

func AllRoute() Route              { return Route{Kind: RouteAll} }
func UngroupedRoute() Route        { return Route{Kind: RouteUngrouped} }
func GroupRoute(name string) Route { return Route{Kind: RouteGroup, Group: name} }
func HistoryRoute() Route          { return Route{Kind: RouteHistory} }
func SettingsRoute() Route         { return Route{Kind: RouteSettings} }

func RouteForCommand(cmd config.Command, hasGroups bool) Route {
	if g := trimmedGroup(cmd.Group); g != "" {
		return GroupRoute(g)
	}
	if hasGroups {
		return UngroupedRoute()
	}
	return AllRoute()
}

func (r Route) IsCommands() bool {
	return r.Kind != RouteHistory && r.Kind != RouteSettings
}

func (r Route) GroupName() string {
	if r.Kind == RouteGroup {
		return r.Group
	}
	return ""
}

func (r Route) Scope() (string, bool) {
	switch r.Kind {
	case RouteGroup:
		return r.Group, true
	case RouteUngrouped:
		return "未分组", true
	default:
		return "全部命令", false
	}
}

func (r Route) ListTitle(query string) string {
	scope, scoped := r.Scope()
	if query != "" && scoped {
		return "「" + scope + "」搜索结果"
	}
	if query != "" {
		return "搜索结果"
	}
	return scope
}

func (r Route) ListPlaceholder() string {
	scope, scoped := r.Scope()
	if !scoped {
		return "搜索全部命令"
	}
	return "在「" + scope + "」中搜索"
}

func (r Route) MatchesGroup(group string) bool {
	g := strings.TrimSpace(group)
	switch r.Kind {
	case RouteGroup:
		return g == r.Group
	case RouteUngrouped:
		return g == ""
	default:
		return true
	}
}

func (r Route) MatchesText(name, command, group, lowerQuery string) bool {
	if lowerQuery == "" {
		return true
	}
	if strings.Contains(strings.ToLower(name), lowerQuery) || strings.Contains(strings.ToLower(command), lowerQuery) {
		return true
	}
	_, scoped := r.Scope()
	return !scoped && strings.Contains(strings.ToLower(strings.TrimSpace(group)), lowerQuery)
}

func (r Route) MatchesFields(name, command, group, query string) bool {
	g := strings.TrimSpace(group)
	if !r.MatchesGroup(g) {
		return false
	}
	return r.MatchesText(name, command, g, strings.ToLower(strings.TrimSpace(query)))
}

func (r Route) MatchesCommand(cmd config.Command, query string) bool {
	return r.MatchesFields(cmd.Name, cmd.Command, trimmedGroup(cmd.Group), query)
}

func AddedNotice(group *string) string {
	if group == nil || strings.TrimSpace(*group) == "" {
		return "已新增到未分组，点「保存更改」后生效"
	}
	return "已新增到「" + strings.TrimSpace(*group) + "」，点「保存更改」后生效"
}

func trimmedGroup(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}
