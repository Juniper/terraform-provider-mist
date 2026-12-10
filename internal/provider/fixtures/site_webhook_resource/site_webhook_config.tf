
name = "test-comprehensive-webhook"
url = "https://webhook.example.com/endpoint"
type = "oauth2"
default_action = "permit"
enabled = true
topics = [
  "alarms",
  "device-events"
]
headers = {
  "Authorization" = "Bearer comprehensive-token"
  "X-Webhook-Source" = "mist-cloud"
  "X-Event-Version" = "v2"
  "Content-Type" = "application/json"
  "X-API-Key" = "api-key-12345"
}
oauth2_grant_type = "client_credentials"
oauth2_client_id = "comprehensive-client-id"
oauth2_client_secret = "comprehensive-client-secret"
oauth2_username = "oauth2-test-username"
oauth2_password = "oauth2-test-password"
oauth2_token_url = "https://oauth2.example.com/token"
oauth2_scopes = [
  "webhook:write",
  "events:read",
  "webhooks:manage",
  "admin:read"
]
secret = "webhook-secret-key-12345"
splunk_token = "splunk-hec-token-67890"
single_event_per_message = true
verify_cert = false
␞
name       = "test-rules-webhook"
url        = "https://webhook.example.com/rules-endpoint"
type       = "http-post"
enabled    = true
default_action = "block"
topics = [
  "device-events",
  "alarms"
]
rules = {
  "device-events" = [
    {
      action = "accept"
      matching = {
        type = ["AP_DISCONNECTED", "SW_DISCONNECTED"]
      }
    },
    {
      action = "drop"
      matching = {
        type = ["AP_RESTARTED"]
      }
    }
  ]
  "alarms" = [
    {
      action = "accept"
      matching = {
        severity = ["critical", "major"]
      }
    }
  ]
}
