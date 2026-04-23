# RB OCS Collector

A high-performance Go-based service designed to listen for OCS Inventory data and forward it directly to a Kafka topic as JSON. This service is a key component for integrating asset discovery into the **redborder NDR** platform.

## Overview

The RB OCS Collector acts as a lightweight ingestion layer that receives inventory reports from OCS agents, handles data decompression, and extracts relevant fields into a structured JSON format suitable for real-time processing within the redborder ecosystem.

## Features

- **OCS Inventory Support**: Fully handles `PROLOG` and `INVENTORY` queries from OCS agents.
- **Kafka Integration**: Streams extracted data directly to Kafka topics with support for gzip compression and delivery guarantees.
- **Flexible Field Mapping**: Dynamically map any OCS XML path to custom JSON fields using simple dot notation via the configuration file.
- **Automatic Decompression**: Seamlessly handles `zlib` compressed payloads sent by OCS agents.
- **Security Hardening**: Runs as a dedicated `rb-ocs-collector` system user with restricted filesystem permissions.
- **Enterprise Ready**: Includes systemd integration and RPM packaging for RHEL/CentOS/Fedora deployments.

## Prerequisites

- [Go](https://go.dev/doc/install) 1.20 or higher.
- A running Kafka broker (part of your redborder infrastructure).
- `rpm-build` (for building the RPM package).

## Building the Project

### Local Binary Build
```bash
make build
```

### RPM Package Build
```bash
make rpm
```

## Configuration

The application uses `config.yaml`, which is typically located at `/etc/rb-ocs-collector/config.yaml`.

### Example Configuration

```yaml
listen_addr: "0.0.0.0:8088"
debug: true

kafka:
  brokers: ["localhost:9092"]
  topic: "rb_ocs"
  compression: "gzip"
  required_acks: 1

# Map OCS XML paths to Kafka JSON fields
# Usage: json_field_name: "XML.PATH.TO.VALUE"
fields:
  inventory_timestamp: "REQUEST.CONTENT.HARDWARE.DATELASTLOGGEDUSER"
  hostname: "REQUEST.CONTENT.HARDWARE.NAME"
  ip_address: "REQUEST.CONTENT.HARDWARE.IPADDR"
  os: "REQUEST.CONTENT.HARDWARE.OSNAME"
  uuid: "REQUEST.CONTENT.HARDWARE.UUID"
  device_id: "REQUEST.DEVICEID"
```

## Field Mapping Logic

The proxy provides flexible path extraction. Whether the OCS agent sends a `<REQUEST>` or `<INVENTORY>` root, you can access nested values using dot notation. 

- **Continuity**: If a configured path is missing in a specific request, the proxy logs a warning (in debug mode) and sets the JSON value to `null`, ensuring the pipeline remains stable.

## Helper Tools

### OCS Path Finder (`ocs-paths`)
The `ocs-paths` tool is an engineering utility designed to help you discover the available XML paths in your specific OCS inventory files. This is particularly useful for building your `config.yaml` field mappings.

**Usage:**
```bash
# Generate a local OCS inventory file using the agent
ocsinventory-agent --local .

# Use the tool to analyze the generated .ocs file
ocs-paths *.ocs
```

**Example Output:**
```text
Analyzing: sample_request.ocs
----------------------------------------
REQUEST.CONTENT.BIOS.BVERSION
REQUEST.CONTENT.HARDWARE.NAME
REQUEST.DEVICEID
...
```
You can then copy these paths directly into your `config.yaml` under the `fields` section.

## Service Management

The RPM installation automatically creates the required system user and registers the service.

```bash
# Start and enable the service
sudo systemctl enable --now rb-ocs-collector

# Monitor execution logs
sudo journalctl -u rb-ocs-collector -f
```

## Testing

Verify the service is listening by simulating a prolog request:

```bash
curl -X POST http://localhost:8088/ocsinventory -d "<QUERY>PROLOG</QUERY>"
```
Y>"
```
