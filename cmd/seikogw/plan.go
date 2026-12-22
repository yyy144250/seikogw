package main

import (
	"context"
	"errors"
	"github.com/yyy144250/seikogw/internal/config"
	"github.com/yyy144250/seikogw/internal/plan"
	"strings"
	"time"
)

const planRoute = config.PlanProvider

type PlanAccountView struct{ ID, Email, AccountRef, Health string }

func (d *Desktop) PlanAccounts() ([]PlanAccountView, error) {
	if d.plans == nil {
		return nil, errors.New("桌面订阅服务未初始化")
	}
	a, err := d.plans.Profiles()
	out := make([]PlanAccountView, 0, len(a))
	for _, v := range a {
		out = append(out, PlanAccountView{v.ID, v.Email, config.PlanSource(v.ID).Account, v.Health})
	}
	return out, err
}

func (d *Desktop) AuthorizePlan(previous string) error {
	if d.browser == nil || d.plans == nil {
		return errors.New("请在桌面应用内授权")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	return d.plans.Login(ctx, previous, d.browser)
}

func (d *Desktop) RevokePlan(id string) error {
	d.planChange.Lock()
	defer d.planChange.Unlock()
	d.mu.Lock()
	active := d.planID == id
	d.mu.Unlock()
	if d.plans == nil || id == "" {
		return errors.New("请选择订阅账号")
	}
	if active {
		return errors.New("请先停止该订阅网关")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := d.plans.Revoke(ctx, id); err != nil {
		return err
	}
	return d.refresh(0)
}

func (d *Desktop) PlanModels(id string) ([]plan.Model, error) {
	if d.plans == nil || id == "" {
		return nil, errors.New("请选择订阅账号")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return (plan.Driver{Store: d.plans, ID: id}).Models(ctx)
}

func (d *Desktop) StartPlan(id, model string, port int) error {
	d.planChange.Lock()
	defer d.planChange.Unlock()
	models, e := d.PlanModels(id)
	if e != nil {
		return e
	}
	for _, m := range models {
		if m.Slug != model || strings.HasPrefix(model, "-") || !safeModel.MatchString(model) {
			continue
		}
		cfg := config.Config{Policy: config.Policy{Targets: []config.Target{{
			Source: config.PlanSource(id), ProviderID: planRoute, Model: model, ResponsesOnly: true, RequireCompleted: true, Driver: plan.Driver{Store: d.plans, ID: id},
		}}}}
		d.mu.Lock()
		defer d.mu.Unlock()
		if e = d.serve(cfg, planRoute, model, port, false, 0); e != nil {
			return e
		}
		d.planID = id
		return nil
	}
	return errors.New("请刷新该账号的订阅模型目录")
}

func (d *Desktop) PlanQuota(id string, refresh bool) ([]plan.Sample, error) {
	if id == "" || d.plans == nil {
		return nil, errors.New("请选择已授权账号")
	}
	if !refresh {
		return d.plans.History(id)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return (plan.Driver{Store: d.plans, ID: id}).Quota(ctx)
}
