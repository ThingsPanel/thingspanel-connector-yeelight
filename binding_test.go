package main

import (
	"context"
	sdk "github.com/thingspanel/device-connector-sdk-go"
	"testing"
)

func TestBindingLifecycle(t *testing.T) {
	ctx := context.Background()
	h := newHandler(sdk.ConnectorInfo{})
	cfg := map[string]any{"base_url": "fixture", "remote_id": "original"}
	if e := h.OnDeviceAdd(ctx, sdk.DeviceAddRequest{DeviceID: "platform", DeviceConfig: cfg, AccessToken: "synthetic-token"}); e != nil {
		t.Fatal(e)
	}
	cfg["remote_id"] = "mutated"
	c, tokens := h.snapshot()
	if c["platform"]["remote_id"] != "original" || tokens["platform"] != "synthetic-token" {
		t.Fatal("snapshot alias/token lost")
	}
	if e := h.OnConfigUpdate(ctx, sdk.ConfigUpdateRequest{DeviceID: "platform", DeviceConfig: cfg}); e != nil {
		t.Fatal(e)
	}
	c, _ = h.snapshot()
	if c["platform"]["remote_id"] != "mutated" {
		t.Fatal("configuration not replaced")
	}
	h.OnDeviceDelete(ctx, sdk.DeviceDeleteRequest{DeviceID: "platform"})
	c, tokens = h.snapshot()
	if len(c) != 0 || len(tokens) != 0 {
		t.Fatal("binding left behind")
	}
}
func TestCIDRGuard(t *testing.T) {
	k := ""
	if connectorID == "yeelight" {
		k = "YEELIGHT_ALLOWED_CIDRS"
	} else {
		k = "PHILIPS_HUE_ALLOWED_CIDRS"
	}
	t.Setenv(k, "0.0.0.0/0")
	if _, e := allowDial(context.Background(), "tcp", "127.0.0.1:9"); e == nil {
		t.Fatal("broad network accepted")
	}
	t.Setenv(k, "192.0.2.1/32")
	if _, e := allowDial(context.Background(), "tcp", "127.0.0.1:9"); e == nil {
		t.Fatal("unauthorized endpoint accepted")
	}
}
