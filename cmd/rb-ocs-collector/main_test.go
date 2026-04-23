package main

import (
	"testing"

	"github.com/clbanning/mxj/v2"
)

func TestTransform(t *testing.T) {
	xmlData := []byte(`
		<REQUEST>
			<CONTENT>
				<HARDWARE>
					<NAME>test-host</NAME>
					<IPADDR>192.168.1.100</IPADDR>
					<OSNAME>Ubuntu 22.04</OSNAME>
					<UUID>550e8400-e29b-41d4-a716-446655440000</UUID>
				</HARDWARE>
			</CONTENT>
			<DEVICEID>test-device-id</DEVICEID>
		</REQUEST>
	`)

	mv, err := mxj.NewMapXml(xmlData)
	if err != nil {
		t.Fatalf("Failed to parse XML: %v", err)
	}

	fields := map[string]string{
		"hostname":   "REQUEST.CONTENT.HARDWARE.NAME",
		"ip_address": "REQUEST.CONTENT.HARDWARE.IPADDR",
		"os":         "REQUEST.CONTENT.HARDWARE.OSNAME",
		"uuid":       "REQUEST.CONTENT.HARDWARE.UUID",
		"device_id":  "REQUEST.DEVICEID",
		"not_found":  "REQUEST.NONEXISTENT",
	}

	result := transform(mv, fields)

	expected := map[string]interface{}{
		"hostname":   "test-host",
		"ip_address": "192.168.1.100",
		"os":         "Ubuntu 22.04",
		"uuid":       "550e8400-e29b-41d4-a716-446655440000",
		"device_id":  "test-device-id",
		"not_found":  nil,
	}

	for k, v := range expected {
		if result[k] != v {
			t.Errorf("Expected field %s to be %v, got %v", k, v, result[k])
		}
	}
}
