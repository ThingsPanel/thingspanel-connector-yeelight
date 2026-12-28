package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	sdk "github.com/thingspanel/device-connector-sdk-go"
	"net"
	"strings"
	"testing"
)

func TestNativeTCP(t *testing.T) {
	l, e := net.Listen("tcp", "127.0.0.1:55443")
	if e != nil {
		t.Fatal(e)
	}
	defer l.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 2; i++ {
			c, e := l.Accept()
			if e != nil {
				return
			}
			line, _ := bufio.NewReader(c).ReadString('\n')
			if !strings.Contains(line, `"method":"get_prop"`) || !strings.HasSuffix(line, "\r\n") {
				t.Error("not read request")
			}
			fmt.Fprint(c, `{"method":"props","params":{"power":"on"}}`+"\r\n"+`{"id":1,"result":["off","50","3000","16711680","Lamp"]}`+"\r\n")
			c.Close()
		}
	}()
	h := newHandler(sdk.ConnectorInfo{})
	b, _ := json.Marshal(map[string]any{"base_url": "yeelight://127.0.0.1"})
	x, e := h.ListDevices(context.Background(), sdk.DeviceListRequest{Voucher: string(b)})
	if e != nil || x.Total != 1 || x.List[0].DeviceName != "Lamp" {
		t.Fatalf("%#v %v", x, e)
	}
	c, e := newServiceClient(map[string]any{"base_url": "yeelight://127.0.0.1"})
	if e != nil {
		t.Fatal(e)
	}
	d, e := c.devices(context.Background())
	if e != nil || d[0].Values["on"] != false || d[0].Values["brightness_pct"] != 50 {
		t.Fatalf("%#v %v", d, e)
	}
	<-done
}
func TestYeelightEndpointReject(t *testing.T) {
	for _, e := range []string{"http://127.0.0.1", "yeelight://127.0.0.1:9999", "yeelight://u:p@127.0.0.1", "yeelight://127.0.0.1/path"} {
		if _, err := newServiceClient(map[string]any{"base_url": e}); err == nil {
			t.Fatal(e)
		}
	}
}
