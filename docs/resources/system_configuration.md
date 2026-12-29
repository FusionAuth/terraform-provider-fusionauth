# System Configuration Resource

Settings that control various aspects of the system's behavior.

[System Configuration API](https://fusionauth.io/docs/v1/tech/apis/system)

## Example Usage

```hcl
resource "fusionauth_system_configuration" "example" {
  audit_log_configuration {
    delete {
      enabled                  = true
      number_of_days_to_retain = 367
    }
  }
  cors_configuration {
    allowed_methods = ["POST", "PUT"]
  }
}
```

## Argument Reference

* `audit_log_configuration` - (Optional)
  * `delete` - (Optional)
    * `enabled` - (Optional) Whether or not FusionAuth should delete the Audit Log based upon this configuration. When `true` the audit_log_configuration.delete.number_of_days_to_retain will be used to identify audit logs that are eligible for deletion. When this value is set to false audit logs will be preserved forever.
    * `number_of_days_to_retain` - (Optional) The number of days to retain the Audit Log.
* `cors_configuration` - (Optional)
  * `allow_credentials` - (Optional) The Access-Control-Allow-Credentials response header values as described by MDN Access-Control-Allow-Credentials.
  * `allowed_headers` - (Optional) The Access-Control-Allow-Headers response header values as described by MDN Access-Control-Allow-Headers.
  * `allowed_methods` - (Optional) The Access-Control-Allow-Methods response header values as described by MDN Access-Control-Allow-Methods.
  * `allowed_origins` - (Optional) The Access-Control-Allow-Origin response header values as described by MDN Access-Control-Allow-Origin. If the wildcard * is specified, no additional domains may be specified.
  * `debug` - (Optional) Whether or not FusionAuth will log debug messages to the event log. This is primarily useful for identifying why the FusionAuth CORS filter is rejecting a request and returning an HTTP response status code of 403.
  * `enabled` - (Optional) Whether the FusionAuth CORS filter will process requests made to FusionAuth.
  * `exposed_headers` - (Optional) The Access-Control-Expose-Headers response header values as described by MDN Access-Control-Expose-Headers.
  * `preflight_max_age_in_seconds` - (Optional) The Access-Control-Max-Age response header values as described by MDN Access-Control-Max-Age.
* `data` - (Optional) A JSON string that can hold any information about the System that should be persisted.
* `event_log_configuration` - (Optional)
  * `number_to_retain` - (Optional) The number of events to retain. Once the the number of event logs exceeds this configured value they will be deleted starting with the oldest event logs.
* `login_record_configuration` - (Optional)
  * `delete` - (Optional)
    * `enabled` - (Optional) Whether or not FusionAuth should delete the login records based upon this configuration. When `true` the login_record_configuration.delete.number_of_days_to_retain will be used to identify login records that are eligible for deletion. When this value is set to false login records will be preserved forever.
    * `number_of_days_to_retain` - (Optional) The number of days to retain login records.
* `report_timezone` - (Optional) The time zone used to adjust the stored UTC time when generating reports. Since reports are usually rolled up hourly, this timezone will be used for demarcating the hours.
* `token_exchange_audit_log_configuration` - (Optional) Available since FusionAuth `1.70.0`.
  * `number_of_days_to_retain` - (Optional) The number of days to retain Token Exchange audit log entries. The value must be between `1` and `31`. Defaults to `7`.
* `trusted_proxy_configuration` - (Optional)
  * `trust_policy` - (Optional) How FusionAuth resolves the client IP address from the `X-Forwarded-For` header. FusionAuth uses the client IP address for IP ACLs, login records, and webhook events. Any client can send an `X-Forwarded-For` header, so a forged value can bypass an IP ACL or put a wrong address in login records and webhook events. Valid values are `All` and `OnlyConfigured`. When not set, creating or destroying this resource applies the server default (`All` before FusionAuth `1.73.0`, `OnlyConfigured` in `1.73.0` and later), and updates keep the current value. If FusionAuth runs behind a proxy, add the proxy addresses to `trusted`. Use `All` only in development.
  * `trusted` - (Optional) An array of trusted proxy addresses. Write each address in IPv4 or IPv6 format, or write a range in CIDR notation, such as `10.0.0.0/24`. FusionAuth ignores the list when `trust_policy` is `All`.
* `ui_configuration` - (Optional)
  * `header_color` - (Optional) A hexadecimal color to override the default menu color in the user interface.
  * `logo_url` - (Optional) A URL of a logo to override the default FusionAuth logo in the user interface.
  * `menu_font_color` - (Optional) A hexadecimal color to override the default menu font color in the user interface.
* `usage_data_configuration` - (Optional) **Note:** This field is only configurable in self-hosted FusionAuth deployments.
  * `enabled` - (Optional) Whether or not FusionAuth collects and sends usage data to improve the product.
* `webhook_event_log_configuration` - (Optional)
  * `enabled` - (Optional) Whether or not FusionAuth should create Webhook Event Logs. When `true` FusionAuth will create an event log for each webhook event and an attempt log for each attempt at sending the event to a webhook.
  * `delete` - (Optional)
    * `enabled` - (Optional) Whether or not FusionAuth should delete the webhook event logs based upon this configuration. When `true` the webhook_event_log_configuration.delete.number_of_days_to_retain will be used to identify webhook event logs that are eligible for deletion. When this value is set to false webhook event logs will be preserved forever.
    * `number_of_days_to_retain` - (Optional) The number of days to retain webhook event logs.
