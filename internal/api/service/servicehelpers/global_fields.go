package servicehelpers

import (
	"github.com/andreasSchauer/finalfantasyxapi/internal/api/service/servicetypes"
)

func applyUserGlobalsDamage(u *servicetypes.CombatUser, fields servicetypes.UserGlobalsDamage) {
	u.CurrentHP = fields.CurrentHP
	u.CurrentMP = fields.CurrentMP
	u.CheerStacks = fields.CheerStacks
	u.FocusStacks = fields.FocusStacks
}

func applyUserGlobalsCritChance(u *servicetypes.CombatUser, fields servicetypes.UserGlobalsCritChance) {
	u.CriticalPlusVal = fields.CriticalPlusVal
	u.LuckStacks = fields.LuckStacks
}

func applyUserGlobalsHitChance(u *servicetypes.CombatUser, fields servicetypes.UserGlobalsHitChance) {
	u.AimStacks = fields.AimStacks
	u.LuckStacks = fields.LuckStacks
}

func applyUserGlobalsCombatFull(u *servicetypes.CombatUser, fields servicetypes.UserGlobalsCombatFull) {
	applyUserGlobalsDamage(u, servicetypes.UserGlobalsDamage{
		CurrentHP: 			fields.CurrentHP,
		CurrentMP: 			fields.CurrentMP,
		CheerStacks: 		fields.CheerStacks,
		FocusStacks: 		fields.FocusStacks,
	})

	applyUserGlobalsCritChance(u, servicetypes.UserGlobalsCritChance{
		CriticalPlusVal: 	fields.CriticalPlusVal,
		LuckStacks: 		fields.LuckStacks,
	})

	applyUserGlobalsHitChance(u, servicetypes.UserGlobalsHitChance{
		AimStacks: 			fields.AimStacks,
		LuckStacks: 		fields.LuckStacks,
	})
}

func applyTargetGlobalsDamage(t *servicetypes.CombatTarget, fields servicetypes.TargetGlobalsDamage) {
	t.CurrentHP = fields.CurrentHP
	t.CurrentMP = fields.CurrentMP
	t.CurrentTick = fields.CurrentTick
	t.CheerStacks = fields.CheerStacks
	t.FocusStacks = fields.FocusStacks
}

func applyTargetGlobalsCritChance(t *servicetypes.CombatTarget, fields servicetypes.TargetGlobalsCritChance) {
	t.JinxStacks = fields.JinxStacks
}

func applyTargetGlobalsHitChance(t *servicetypes.CombatTarget, fields servicetypes.TargetGlobalsHitChance) {
	t.ReflexStacks = fields.ReflexStacks
	t.JinxStacks = fields.JinxStacks
}

func applyTargetGlobalsCombatFull(t *servicetypes.CombatTarget, fields servicetypes.TargetGlobalsCombatFull) {
	applyTargetGlobalsDamage(t, servicetypes.TargetGlobalsDamage{
		CurrentHP: 			fields.CurrentHP,
		CurrentMP: 			fields.CurrentMP,
		CurrentTick: 		fields.CurrentTick,
		CheerStacks: 		fields.CheerStacks,
		FocusStacks: 		fields.FocusStacks,
	})

	applyTargetGlobalsCritChance(t, servicetypes.TargetGlobalsCritChance{
		JinxStacks: 		fields.JinxStacks,
	})

	applyTargetGlobalsHitChance(t, servicetypes.TargetGlobalsHitChance{
		ReflexStacks: 		fields.ReflexStacks,
		JinxStacks: 		fields.JinxStacks,
	})
}