package probe

import (
	"context"
	"encoding/xml"
	"log/slog"

	"github.com/hafio/solace-proxy/internal/model"
)

// The typed structs name only the fields read (design 4.1): other elements
// are skipped, no DTD is processed, and a pointer says "present" for the
// fields whose absence is a different finding from an empty text.

type execResult struct {
	Code   string  `xml:"code,attr"`
	Reason *string `xml:"reason,attr"`
}

// replyDoc is a decoded reply: the execute-result is checked for every kind.
type replyDoc interface {
	execResult() *execResult
}

type routerStatus struct {
	Activity *string `xml:"status>activity"`
}

type redundancyXML struct {
	Role    *string       `xml:"active-standby-role"`
	Mate    *string       `xml:"mate-router-name"`
	Primary *routerStatus `xml:"virtual-routers>primary"`
	Backup  *routerStatus `xml:"virtual-routers>backup"`
}

// p1Doc is /rpc-reply of P1. The own-role activity is read at exactly
// virtual-routers/{primary|backup}/status/activity: the reply holds other
// status elements, for example under the VRRP interfaces (F-H7).
type p1Doc struct {
	XMLName    xml.Name       `xml:"rpc-reply"`
	Result     *execResult    `xml:"execute-result"`
	Redundancy *redundancyXML `xml:"rpc>show>redundancy"`
}

func (d *p1Doc) execResult() *execResult { return d.Result }

type vpnXML struct {
	Name              *string `xml:"name"`
	LocalStatus       *string `xml:"local-status"`
	DownReason        *string `xml:"down-reason"`
	Enabled           *string `xml:"enabled"`
	Operational       *string `xml:"operational"`
	LocallyConfigured *string `xml:"locally-configured"`
}

type vpnListXML struct {
	Entries []vpnXML `xml:"vpn"`
}

// p2aDoc is one page of /rpc-reply of P2a. Cookie holds the raw content of
// more-cookie, which checkCookie decodes as tokens.
type p2aDoc struct {
	XMLName xml.Name    `xml:"rpc-reply"`
	Result  *execResult `xml:"execute-result"`
	VPNs    *vpnListXML `xml:"rpc>show>message-vpn"`
	Cookie  *struct {
		Inner string `xml:",innerxml"`
	} `xml:"more-cookie"`
}

func (d *p2aDoc) execResult() *execResult { return d.Result }

// deref returns the text of an optional element, empty when absent.
func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// readP1 turns a decoded P1 reply into an outcome (design 4.1 steps 3, 5, 6).
// A reply without the redundancy element, without a role, or without the
// own-role activity of a Primary or Backup node is a `parse` failure.
// Strings are trimmed for the comparisons and handed on cut to 256 bytes with
// invalid UTF-8 replaced (step 6); activities outside the five of F-H8 log a
// rate-limited WARN.
func (p *Prober) readP1(spec model.NodeSpec, doc *p1Doc) (model.P1Outcome, *failure) {
	r := doc.Redundancy
	if r == nil {
		return model.P1Outcome{}, parseFailure("rpc-reply/rpc/show/redundancy is missing")
	}
	role := trimXML(deref(r.Role))
	if role == "" {
		return model.P1Outcome{}, parseFailure("rpc-reply/rpc/show/redundancy/active-standby-role is missing or empty")
	}
	var primary, backup *string
	if r.Primary != nil {
		primary = r.Primary.Activity
	}
	if r.Backup != nil {
		backup = r.Backup.Activity
	}
	out := model.P1Outcome{
		Result:          model.ResultOK,
		Role:            model.BrokerText(role),
		PrimaryActivity: model.BrokerText(trimXML(deref(primary))),
		BackupActivity:  model.BrokerText(trimXML(deref(backup))),
		MateRouterName:  model.BrokerText(deref(r.Mate)),
	}
	switch model.RoleFromText(role) {
	case model.RolePrimary:
		if trimXML(deref(primary)) == "" {
			return model.P1Outcome{}, parseFailure("rpc-reply/rpc/show/redundancy/virtual-routers/primary/status/activity is missing or empty")
		}
	case model.RoleBackup:
		if trimXML(deref(backup)) == "" {
			return model.P1Outcome{}, parseFailure("rpc-reply/rpc/show/redundancy/virtual-routers/backup/status/activity is missing or empty")
		}
	}
	p.warnActivity(spec, "primary", trimXML(deref(primary)))
	p.warnActivity(spec, "backup", trimXML(deref(backup)))
	return out, nil
}

// warnActivity logs the rate-limited WARN for an activity text outside the
// five of F-H8 (design 4.1 step 5); the reply is still an answer.
func (p *Prober) warnActivity(spec model.NodeSpec, router, text string) {
	if text == "" || model.Activity(text).Known() {
		return
	}
	if !p.d.Limiter.Allow("activity|" + spec.ID().String() + "|" + router) {
		return
	}
	p.log.LogAttrs(context.Background(), slog.LevelWarn, "activity text outside the known set",
		slog.String("site", string(spec.Site)),
		slog.String("node", string(spec.Name)),
		slog.String("router", router),
		slog.String("activity", model.BrokerText(text)),
	)
}
