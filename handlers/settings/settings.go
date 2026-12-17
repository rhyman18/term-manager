package settings

import (
	"strconv"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/store"
)

type SettingsInput struct {
	WallView          *string `json:"wall_view"`
	SidebarWorkspaces *int64  `json:"sidebar_workspaces"`
	SidebarShortcuts  *int64  `json:"sidebar_shortcuts"`
	AlertKeywords     *string `json:"alert_keywords"`
	Notifications     *bool   `json:"notifications"`
}

func (f *SettingsInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.WallView, rule.Regex(`^(all|none|[1-9][0-9]{0,17})$`)),
		rule.Field(&f.SidebarWorkspaces, rule.Min(1), rule.Max(30)),
		rule.Field(&f.SidebarShortcuts, rule.Min(1), rule.Max(30)),
		rule.Field(&f.AlertKeywords, rule.Max(512)),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SettingsInput]()
	if err != nil {
		return web.Fail(err)
	}

	values := map[string]string{}
	if form.WallView != nil {
		values["wall_view"] = *form.WallView
	}
	if form.SidebarWorkspaces != nil {
		values["sidebar_workspaces"] = strconv.FormatInt(*form.SidebarWorkspaces, 10)
	}
	if form.SidebarShortcuts != nil {
		values["sidebar_shortcuts"] = strconv.FormatInt(*form.SidebarShortcuts, 10)
	}
	if form.AlertKeywords != nil {
		values["alert_keywords"] = *form.AlertKeywords
	}
	if form.Notifications != nil {
		values["notifications"] = map[bool]string{true: "1", false: "0"}[*form.Notifications]
	}

	if err := store.PutSettings(r, values); err != nil {
		return web.Fail(err)
	}
	settings, err := store.UISettings(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(settings)
}
