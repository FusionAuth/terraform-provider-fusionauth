# Application Resource

[Applications API](https://fusionauth.io/docs/v1/tech/apis/applications)

Each [CIMD domain](cimd_domain.md) is backed by a hidden Application that FusionAuth manages for it. That Application is not returned by the Applications API and must not be managed with this resource; manage it through `fusionauth_cimd_domain` instead.

## Example Usage

```hcl
resource "fusionauth_application" "Forum" {
  tenant_id                                  = fusionauth_tenant.portal.id
  authentication_token_configuration_enabled = false
  form_configuration {
    admin_registration_form_id = fusionauth_form.admin_registration.id
    self_service_form_id       = fusionauth_form.self_service.id
  }
  jwt_configuration {
    access_token_id           = fusionauth_key.access_token.id
    enabled                   = true
    id_token_key_id           = fusionauth_key.id_token.id
    refresh_token_ttl_minutes = 43200
    ttl_seconds               = 3600
  }
  lambda_configuration {
    access_token_populate_id = fusionauth_lambda.token_populate.id
    id_token_populate_id     = fusionauth_lambda.id_token_populate.id
  }
  login_configuration {
    allow_token_refresh     = false
    generate_refresh_tokens = false
    require_authentication  = true
  }
  multi_factor_configuration {
    email_template_id = "859f394b-22a6-4fa6-ba55-de700df9e950"
    sms_template_id   = "17760f96-dca7-448b-9a8f-c49016aa7210"
    login_policy      = "Required"
    trust_policy      = "Any"
  }
  name = "Forum"
  oauth_configuration {
    authorized_origin_urls = [
      "http://www.example.com/oauth-callback"
    ]
    authorized_url_validation_policy = "ExactMatch"

    enabled_grants = [
      "authorization_code", "implicit"
    ]

    generate_refresh_tokens       = false
    logout_behavior               = "AllApplications"
    logout_url                    = "http://www.example.com/logout"
    require_client_authentication = false
    scope_handling_policy         = "Strict"
    unknown_scope_policy          = "Reject"
    provided_scope_policy {
      address {
        enabled = false
        required = false
      }
      email {
        enabled = false
        required = false
      }
      phone {
        enabled = false
        required = false
      }
      profile {
        enabled = false
        required = false
      }
    }
  }
  registration_configuration {
    birth_date {
      enabled  = false
      required = false
    }
    confirm_password = false
    enabled          = false
    first_name {
      enabled  = false
      required = false
    }
    full_name {
      enabled  = false
      required = false
    }
    last_name {
      enabled  = false
      required = false
    }
    login_id_type = ""
    middle_name {
      enabled  = false
      required = false
    }
    mobile_phone {
      enabled  = false
      required = false
    }
    preferred_languages {
      enabled  = false
      required = false
    }
    type = ""
  }
  passwordless_configuration_enabled = false
  registration_delete_policy {
    unverified_enabled                  = true
    unverified_number_of_days_to_retain = 30
  }
  universal_configuration {
    universal = false
  }
}
```

### Write-only Client Secret

With Terraform 1.11 or later, the client secret can be set with `oauth_client_secret_wo` so that it is not stored in the plan or state.

```hcl
resource "fusionauth_application" "example" {
  name                           = "Example"
  tenant_id                      = fusionauth_tenant.portal.id
  oauth_client_secret_wo         = var.client_secret
  oauth_client_secret_wo_version = 1
}
```

~> **Note:** Terraform cannot detect a change to a write-only argument. To rotate the secret, change `oauth_client_secret_wo` and increment `oauth_client_secret_wo_version`.

~> **Note:** Import cannot see the write-only arguments, so importing an application reads the client secret into state. The first apply after the import removes it again.

## Argument Reference

* `name` - (Required) The name of the Application.

---

* `access_control_configuration` - (Optional)
  * `ui_ip_access_control_list_id` - (Optional) The Id of the IP Access Control List limiting access to this application.
* `active` - (Optional) Whether or not this Application is active.
* `application_id` - (Optional) The Id to use for the new Application. If not specified a secure random UUID will be generated.
* `authentication_token_configuration_enabled` - (Optional) Determines if Users can have Authentication Tokens associated with this Application. This feature may not be enabled for the FusionAuth application.
* `base_url` - (Optional) The base URL of the Application.
* `clean_speak_configuration` - (Optional)
  * `application_ids` - (Optional) An array of UUIDs that map to the CleanSpeak applications for this Application. It is possible that a single Application in FusionAuth might have multiple Applications in CleanSpeak. For example, a FusionAuth Application for a game might have one CleanSpeak Application for usernames and another Application for chat.
  * `username_moderation` - (Optional)
    * `application_id` - (Optional) The Id of the CleanSpeak application that usernames are sent to for moderation.
    * `enabled` - (Optional) True if CleanSpeak username moderation is enabled.
* `data` - (Optional) A JSON string that can hold any information about the Application that should be persisted.
* `external_identifier_configuration` - (Optional)
  * `two_factor_trust_id_time_to_live_in_seconds` - (Optional) The time in seconds until a two factor trust Id is no longer valid and cannot be used by the Two Factor API.
* `email_configuration` - (Optional)
  * `email_update_template_id` - (Optional) The Id of the Email Template used to send emails to users when their email address is updated. When configured, this value will take precedence over the same configuration from the Tenant when an application context is known.
  * `email_verification_template_id` - (Optional) The Id of the Email Template used to send emails to users to verify that their email address is valid. When configured, this value will take precedence over the same configuration from the Tenant when an application context is known.
  * `email_verified_template_id` - (Optional) The Id of the Email Template used to verify user emails. When configured, this value will take precedence over the same configuration from the Tenant when an application context is known.
  * `forgot_password_template_id` - (Optional) The Id of the Email Template that is used when a user is sent a forgot password email. When configured, this value will take precedence over the same configuration from the Tenant when an application context is known.
  * `login_id_in_use_on_create_template_id` - (Optional) The Id of the Email Template used to send emails to users when another user attempts to create an account with their login Id. When configured, this value will take precedence over the same configuration from the Tenant when an application context is known.
  * `login_id_in_use_on_update_template_id` - (Optional) The Id of the Email Template used to send emails to users when another user attempts to update an existing account to use their login Id. When configured, this value will take precedence over the same configuration from the Tenant when an application context is known.
  * `login_new_device_template_id` - (Optional) The Id of the Email Template used to send emails to users when they log in on a new device. When configured, this value will take precedence over the same configuration from the Tenant when an application context is known.
  * `login_suspicious_template_id` - (Optional) The Id of the Email Template used to send emails to users when a suspicious login occurs. When configured, this value will take precedence over the same configuration from the Tenant when an application context is known.
  * `passwordless_email_template_id` - (Optional) The Id of the Passwordless Email Template, sent to users when they start a passwordless login. When configured, this value will take precedence over the same configuration from the Tenant when an application context is known.
  * `password_reset_success_template_id` - (Optional) The Id of the Email Template used to send emails to users when they have completed a 'forgot password' workflow and their password has been reset. When configured, this value will take precedence over the same configuration from the Tenant when an application context is known.
  * `password_update_template_id` - (Optional) The Id of the Email Template used to send emails to users when their password has been updated. When configured, this value will take precedence over the same configuration from the Tenant when an application context is known.
  * `set_password_email_template_id` - (Optional) The Id of the Email Template that is used when a user had their account created for them and they must set their password manually and they are sent an email to set their password. When configured, this value will take precedence over the same configuration from the Tenant when an application context is known.
  * `two_factor_method_add_template_id` - (Optional) The Id of the Email Template used to send emails to users when a MFA method has been added to their account. When configured, this value will take precedence over the same configuration from the Tenant when an application context is known.
  * `two_factor_method_remove_template_id` - (Optional) The Id of the Email Template used to send emails to users when a MFA method has been removed from their account. When configured, this value will take precedence over the same configuration from the Tenant when an application context is known.
* `form_configuration` - (Optional)
  * `admin_registration_form_id` - (Optional) The unique Id of the form to use for the Add and Edit User Registration form when used in the FusionAuth admin UI.
  * `self_service_form_configuration` - (Optional)
    * `require_current_password_on_password_change` - (Optional) When enabled a user will be required to provide their current password when changing their password on a self-service account form.
  * `self_service_form_id` - (Optional) The unique Id of the form to to enable authenticated users to manage their profile on the account page.
* `jwt_configuration` - (Optional)
  * `access_token_id` - (Optional) The Id of the signing key used to sign the access token.
  * `access_token_verification_key_ids` - (Optional) The list of access token verification key Ids that are trusted by this application. `access_token_id` is implicitly included in this list and does not need to be explicitly specified. If `access_token_id` is changed to a new key and the old key is supplied in this field, then this facilitates key rotation because FusionAuth will trust JWTs signed by both keys, while only signing JWTs with the new key. Requires FusionAuth 1.69.0 or later.
  * `enabled` - (Optional) Indicates if this application is using the JWT configuration defined here or the global JWT configuration defined by the System Configuration. If this is false the signing algorithm configured in the System Configuration will be used. If true the signing algorithm defined in this application will be used.
  * `id_token_key_id` - (Optional) The Id of the signing key used to sign the Id token.
  * `id_token_verification_key_ids` - (Optional) The list of Id token verification key Ids that are trusted by this application. `id_token_key_id` is implicitly included in this list and does not need to be explicitly specified. If `id_token_key_id` is changed to a new key and the old key is supplied in this field, then this facilitates key rotation because FusionAuth will trust JWTs signed by both keys, while only signing JWTs with the new key. Requires FusionAuth 1.69.0 or later.
  * `refresh_token_expiration_policy` - (Optional) The Refresh Token expiration policy. The possible values are: Fixed - the expiration is calculated from the time the token is issued.  SlidingWindow - the expiration is calculated from the last time the token was used. SlidingWindowWithMaximumLifetime - the expiration is calculated from the last time the token was used, or until `refresh_token_sliding_window_maximum_ttl_in_minutes` is reached.
  * `refresh_token_sliding_window_maximum_ttl_in_minutes` - (Optional) The maximum lifetime of a refresh token when using a refresh token expiration policy of `SlidingWindowWithMaximumLifetime`. Value must be greater than 0.
  * `refresh_token_ttl_minutes` - (Optional) The length of time in minutes the JWT refresh token will live before it is expired and is not able to be exchanged for a JWT.
  * `refresh_token_usage_policy` - (Optional) The refresh token usage policy. The following are valid values: Reusable - the token does not change after it was issued. OneTimeUse - the token value will be changed each time the token is used to refresh a JWT. The client must store the new value after each usage. Defaults to Reusable.
  * `ttl_seconds` - (Optional) The length of time in seconds the JWT will live before it is expired and no longer valid.
* `lambda_configuration` - (Optional)
  * `access_token_populate_id` - (Optional) The Id of the Lambda that will be invoked when an access token is generated for this application. This will be utilized during OAuth2 and OpenID Connect authentication requests as well as when an access token is generated for the Login API.
  * `id_token_populate_id` - (Optional) The Id of the Lambda that will be invoked when an Id token is generated for this application during an OpenID Connect authentication request.
  * `multi_factor_requirement_id` - (Optional) The Id of the lambda that will be invoked during the login process to determine the multi-factor authentication requirements for a given user at the time of login.
  * `samlv2_populate_id` - (Optional) The Id of the Lambda that will be invoked when a a SAML response is generated during a SAML authentication request.
  * `self_service_registration_validation_id` - (Optional) The unique Id of the lambda that will be used to perform additional validation on registration form steps.
  * `userinfo_populate_id` - (Optional) The Id of the Lambda that will be invoked when a UserInfo response is generated for this application.
* `login_configuration` - (Optional)
  * `allow_token_refresh` - (Optional) Indicates if a JWT may be refreshed using a Refresh Token for this application. This configuration is separate from issuing new Refresh Tokens which is controlled by the generateRefreshTokens parameter. This configuration indicates specifically if an existing Refresh Token may be used to request a new JWT using the Refresh API.
  * `generate_refresh_tokens` - (Optional) Indicates if a Refresh Token should be issued from the Login API
  * `require_authentication` - (Optional) Indicates if the Login API should require an API key. If you set this value to false and your FusionAuth API is on a public network, anyone may attempt to use the Login API.
* `multi_factor_configuration` - (Optional)
  * `email_template_id` - (Optional) The Id of the email template that is used when notifying a user to complete a multi-factor authentication request.
  * `login_policy` - (Optional) When enabled and a user has one or more two-factor methods configured, the user will be required to complete a two-factor challenge during login. When disabled, even when a user has configured one or more two-factor methods, the user will not be required to complete a two-factor challenge during login. When required, the user will be required to complete a two-factor challenge during login. When set to `ChallengeOnMediumRisk` or `ChallengeOnHighRisk`, a two-factor challenge is required only when the Intelligent MFA composite risk level is medium-or-higher or high, respectively (available since FusionAuth `1.68.0`). Possible values are `Enabled`, `Disabled`, `Required`, `ChallengeOnMediumRisk` or `ChallengeOnHighRisk`.
  * `sms_template_id` - (Optional) The Id of the SMS template that is used when notifying a user to complete a multi-factor authentication request.
  * `trust_policy` - (Optional) When `multi_factor_configuration.login_policy` is set to `Enabled`, this trust policy is utilized when determining if a user must complete a two-factor challenge during login. Possible values are `Any`, `This` or `None`.
* `oauth_client_secret_wo` - (Optional) The OAuth 2.0 client secret, as a write-only argument that is not stored in state. It is sent to FusionAuth on create and whenever `oauth_client_secret_wo_version` changes. Conflicts with `oauth_configuration.client_secret`. Requires Terraform 1.11 or later.
* `oauth_client_secret_wo_version` - (Optional) The version of `oauth_client_secret_wo`. Required with `oauth_client_secret_wo`.
* `oauth_configuration` - (Optional)
  * `authorized_origin_urls` (Optional) An array of URLs that are the authorized origins for FusionAuth OAuth.
  * `authorized_redirect_urls` - (Optional) An array of URLs that are the authorized redirect URLs for FusionAuth OAuth. FusionAuth 1.71.0 and above reject a URL that contains a fragment (`#`).
  * `authorized_resource_uris` - (Optional) An array of authorized resource URIs for FusionAuth OAuth.
  * `authorized_url_validation_policy` - (Optional) Determines whether wildcard expressions will be allowed in the authorized_redirect_urls and authorized_origin_urls.
  * `client_authentication_policy` - (Optional) Determines the client authentication requirements for the OAuth 2.0 Token endpoint.
  * `client_secret` - (Optional) The OAuth 2.0 client secret. If you leave this blank during a POST, a secure secret will be generated for you. If you leave this blank during PUT, the previous value will be maintained. For both POST and PUT you can provide a value and it will be stored. Conflicts with `oauth_client_secret_wo`.
  * `consent_mode` (Optional) Controls the policy for prompting a user to consent to requested OAuth scopes. This configuration only takes effect when `application.oauthConfiguration.relationship` is `ThirdParty`. The possible values are:
    * `AlwaysPrompt` - Always prompt the user for consent.
    * `RememberDecision` - Remember previous consents; only prompt if the choice expires or if the requested or required scopes have changed. The duration of this persisted choice is controlled by the Tenant’s `externalIdentifierConfiguration.rememberOAuthScopeConsentChoiceTimeToLiveInSeconds` value.
    * `NeverPrompt` - The user will be never be prompted to consent to requested OAuth scopes. Permission will be granted implicitly as if this were a `FirstParty` application. This configuration is meant for testing purposes only and should not be used in production.
  * `debug` - (Optional) Whether or not FusionAuth will log a debug Event Log. This is particular useful for debugging the authorization code exchange with the Token endpoint during an Authorization Code grant."
  * `device_verification_url` - (Optional) The device verification URL to be used with the Device Code grant type, this field is required when device_code is enabled.
  * `enabled_grants` - (Optional) The enabled grants for this application. In order to utilize a particular grant with the OAuth 2.0 endpoints you must have enabled the grant.
  * `generate_refresh_tokens` - (Optional) Determines if the OAuth 2.0 Token endpoint will generate a refresh token when the offline_access scope is requested.
  * `logout_behavior` - (Optional) Behavior when /oauth2/logout is called.
  * `logout_url` - (Optional) The logout URL for the Application. FusionAuth will redirect to this URL after the user logs out of OAuth.
  * `proof_key_for_code_exchange_policy` - (Optional) Determines the PKCE requirements when using the authorization code grant.
  * `provided_scope_policy` - (Optional) Configures which of the default scopes are enabled and required.
  * `address`
    * `enabled` - (Optional)
    * `required` - (Optional)
  * `email`
    * `enabled` - (Optional)
    * `required` - (Optional)
  * `phone`
    * `enabled` - (Optional)
    * `required` - (Optional)
  * `profile`
    * `enabled` - (Optional)
    * `required` - (Optional)
  * `relationship` (Optional) The application’s relationship to the OAuth server. The possible values are:
    * `FirstParty` - The application has the same owner as the authorization server. Consent to requested OAuth scopes is granted implicitly.
    * `ThirdParty` - The application is external to the authorization server. Users will be prompted to consent to requested OAuth scopes based on the application object’s `oauthConfiguration.consentMode` value. Note: An Essentials or Enterprise plan is required to utilize third-party applications.
  * `require_client_authentication` - (Optional) Determines if the OAuth 2.0 Token endpoint requires client authentication. If this is enabled, the client must provide client credentials when using the Token endpoint. The client_id and client_secret may be provided using a Basic Authorization HTTP header, or by sending these parameters in the request body using POST data.
  * `require_registration` - (Optional) When enabled the user will be required to be registered, or complete registration before redirecting to the configured callback in the authorization code grant or the implicit grant. This configuration does not currently apply to any other grant.
  * `unknown_scope_policy` - (Required) Controls the policy for handling unknown scopes on an OAuth request. The possible values are:
    * `Allow` - Unknown scopes will be allowed on the request, passed through the OAuth workflow, and written to the resulting tokens without consent.
    * `Remove` - Unknown scopes will be removed from the OAuth workflow, but the workflow will proceed without them.
    * `Reject` - Unknown scopes will be rejected and cause the OAuth workflow to fail with an error.
  * `scope_handling_policy` - (Required) Controls the policy for handling of OAuth scopes when populating JWTs and the UserInfo response. The possible values are:
    * `Compatibility` - OAuth workflows will populate JWT and UserInfo claims in a manner compatible with versions of FusionAuth before version 1.50.0.
    * `Strict` - OAuth workflows will populate token and UserInfo claims according to the OpenID Connect 1.0 specification based on requested and consented scopes.
* `passwordless_configuration_enabled` - (Optional, Deprecated) Determines if passwordless login is enabled for this application. This parameter has been deprecated in favor of the more robust `passwordless_configuration` block. Please use that block to configure passwordless login for this application.
* `passwordless_configuration` - (Optional)
  * `enabled` - (Optional) Determines if passwordless login is enabled for this application.
  * `email_login_strategy` - (Optional) The strategy to use for passwordless logins that utilize email. This configuration is only relevant if `passwordless_configuration.enabled` is set to true. Possible values are `ClickableLink` or `FormField`.
  * `phone_login_strategy` - (Optional) The strategy to use for passwordless logins that utilize phone. This configuration is only relevant if `passwordless_configuration.enabled` is set to true. Possible values are `ClickableLink` or `FormField`.
* `phone_configuration` - (Optional)
  * `forgot_password_template_id` - (Optional) The Id of the Message Template that is used when sending a user a forgot password message.
  * `identity_update_template_id` - (Optional) The Id of the Message Template used to send a message to a user when their phone number has been updated. The message will be sent to both their new and old phone numbers.
  * `login_id_in_use_on_create_template_id` - (Optional) The Id of the Message Template used to send a message to a user when another user attempts to create an account with their login Id.
  * `login_id_in_use_on_update_template_id` - (Optional) The Id of the Message Template used to send a message to a user when another user attempts to update an existing account to use their login Id.
  * `login_new_device_template_id` - (Optional) The Id of the Message Template used to send a message to a user when they log in on a new device.
  * `login_suspicious_template_id` - (Optional) The Id of the Message Template used to send a message to a user when a suspicious login using their login Id occurs.
  * `passwordless_template_id` - (Optional) The Id of the Passwordless Message Template, sent to users when they start a passwordless login.
  * `password_reset_success_template_id` - (Optional) The Id of the Message Template used to send a message to a user when they have completed a 'forgot password' workflow and their password has been reset.
  * `password_update_template_id` - (Optional) The Id of the Message Template used to send a message to a user when their password has been updated.
  * `set_password_template_id` - (Optional) The Id of the SMS Message Template used when a user must set their password manually after their account was created for them (by an admin, for example).
  * `two_factor_method_add_template_id` - (Optional) The Id of the Message Template used to send a message to a user when a MFA method has been added to their account.
  * `two_factor_method_remove_template_id` - (Optional) The Id of the Message Template used to send a message to a user when a MFA method has been removed from their account.
  * `verification_complete_template_id` - (Optional) The Id of the Message Template used to notify a user that their phone number has been verified.
  * `verification_template_id` - (Optional) The Id of the Message Template used to send SMS messages to users to verify that their phone number is valid.
* `registration_configuration` - (Optional)
  * `birth_date` - (Optional)
    * `enabled` - (Optional)
    * `required` - (Optional)
  * `complete_registration`- (Optional) Users cannot self-register, but can complete missing information from an existing registration. Defaults to `false`. When `true`, any registered user logging in to this application using hosted login pages is prompted to complete missing registration information based on the application's configured registration form. If `application.registrationConfiguration.enabled` is `true`, `completeRegistration` is ignored. In that case, users can create a registration or complete profile information.
  * `confirm_password` - (Optional)
  * `enabled` - (Optional) Determines if self service registration is enabled for this application. When this value is false, you may still use the Registration API, this only affects if the self service option is available during the OAuth 2.0 login.
  * `first_name` - (Optional)
    * `enabled` - (Optional)
    * `required` - (Optional)
  * `form_id` - (Optional) The Id of an associated Form when using advanced registration configuration type. This field is required when application.registrationConfiguration.type is set to advanced.
  * `full_name` - (Optional)
    * `enabled` - (Optional)
    * `required` - (Optional)
  * `last_name` - (Optional)
    * `enabled` - (Optional)
    * `required` - (Optional)
  * `login_id_type` - (Optional) The unique login Id that will be collected during registration. A value of `email` or `phoneNumber` is preferred because they are globally unique. The possible values are: `email`, `phoneNumber` or `username`.
  * `middle_name` - (Optional)
    * `enabled` - (Optional)
    * `required` - (Optional)
  * `mobile_phone` - (Optional)
    * `enabled` - (Optional)
    * `required` - (Optional)
  * `preferred_languages` - (Optional)
    * `enabled` - (Optional)
    * `required` - (Optional)
  * `type` - (Optional) The type of registration flow.
* `registration_delete_policy` - (Optional)
  * `unverified_enabled` - (Optional) Indicates that users without a verified registration for this application will have their registration permanently deleted after application.registrationDeletePolicy.unverified.numberOfDaysToRetain days.
  * `unverified_number_of_days_to_retain` - (Optional) The number of days from registration a user’s registration will be retained before being deleted for not completing registration verification. This field is required when application.registrationDeletePolicy.enabled is set to true. Value must be greater than 0.
* `samlv2_configuration` - (Optional)
  * `assertion_encryption_configuration` - (Optional)
    * `digest_algorithm` - (Optional) The message digest algorithm to use when encrypting the symmetric key for transport. The possible values are: SHA1 - SHA-1 hashing algorithm, SHA256 - SHA-256 hashing algorithm, SHA384 - SHA-384 hashing algorithm or SHA512 - SHA-512 hashing algorithm. Using SHA256 or higher is recommended.
    * `enabled` - (Optional) Determines if SAML assertion encryption is enabled for this Application.
    * `encryption_algorithm` - (Optional) The symmetric key encryption algorithm that will be used to encrypt SAML assertions. A new symmetric key will be generated every time an assertion is encrypted. AES ciphers can operate in Cipher Block Chaining (CBC) or Galois/Counter Mode (GCM). The possible values are: AES128, AES192, AES256, AES128GCM, AES192GCM, AES256GCM or TripleDES.
    * `key_location` - (Optional) The location that the encrypted symmetric key information will be placed in the SAML response in relation to the EncryptedData element containing the encrypted assertion value. The possible values are: Child (The EncryptedKey element will be wrapped in a KeyInfo element and added inside the EncryptedData) or Sibling (The EncryptedKey element will be added to the document as a sibling of EncryptedData).
    * `key_transport_algorithm` - (Optional) The encryption algorithm used to encrypt the symmetric key for transport in the SAML response. The possible values are: RSAv15, RSA_OAEP or RSA_OAEP_MGF1P.
    * `key_transport_encryption_key_id` - (Optional) The unique Id of the Key used to encrypt the symmetric key for transport in the SAML response. The selected Key must contain an RSA certificate. This parameter is required when application.samlv2Configuration.assertionEncryptionConfiguration.enabled is set to true.
    * `mask_generation_function` - (Optional) The mask generation function and hash function to use for the Optimal Asymmetric Encryption Padding when encrypting a symmetric key for transport. The possible values are: MGF1_SHA1, MGF1_SHA224, MGF1_SHA256, MGF1_SHA384 or MGF1_SHA512. This value is only used when the `application.samlv2Configuration.assertionEncryptionConfiguration.keyTransportAlgorithm` is set to RSA_OAEP. RSAv15 does not require a message digest function, and RSA_OAEP_MGF1P will always use MGF1_SHA1 regardless of this value.
  * `audience` - (Optional) The audience for the SAML response sent to back to the service provider from FusionAuth. Some service providers require different audience values than the issuer and this configuration option lets you change the audience in the response.
  * `authorized_redirect_urls` - (Required) An array of URLs that are the authorized redirect URLs for FusionAuth OAuth.
  * `callback_url` - (Required) The URL of the callback (sometimes called the Assertion Consumer Service or ACS). This is where FusionAuth sends the browser after the user logs in via SAML.
  * `debug` - (Optional) Whether or not FusionAuth will log SAML debug messages to the event log. This is useful for debugging purposes.
  * `default_verification_key_id` - (Optional, Deprecated) Default verification key to use for HTTP Redirect Bindings, and for POST Bindings when no key is found in request. In version 1.69.0 and above, use `verification_key_ids` instead. This field will continue to be populated with the first entry in `verification_key_ids` for backward compatibility, so removing it from your configuration no longer clears it. Set `verification_key_ids` instead. Conflicts with `verification_key_ids`. See the [1.69.0 Key Configuration Migration Guide](https://fusionauth.io/docs/operate/troubleshooting/1-69-0-migration-guide#fusionauth-as-a-saml-idp).
  * `enabled` - (Optional) Whether or not the SAML IdP for this Application is enabled or not.
  * `initiated_login` - (Optional)
    * `enabled` - (Optional) Determines if SAML v2 IdP initiated login is enabled for this application. See application.samlv2Configuration.authorizedRedirectURLs for information on which destination URLs are allowed.
    * `name_id_format` - (Optional) The value sent in the AuthN response to the SAML v2 Service Provider in the NameID assertion.
  * `issuer` - (Required) The issuer that identifies the service provider and allows FusionAuth to load the correct Application and SAML configuration. If you don’t know the issuer, you can often times put in anything here and FusionAuth will display an error message with the issuer from the service provider when you test the SAML login.
  * `key_id` - (Optional) The id of the Key used to sign the SAML response. If you do not specify this property, FusionAuth will create a new key and associate it with this Application.
  * `login_hint_configuration` - (Optional)
    * `enabled` - (Optional) When enabled, FusionAuth will accept a username or email address as a login hint on a custom HTTP request parameter.
    * `name_id_format` - (Optional) The name of the login hint parameter provided by the service provider on an AuthnRequest. If this parameter is present, its value will be used to pre-populate the username field on the FusionAuth login form.
  * `logout` - (Optional)
    * `behavior` - (Optional) This configuration is functionally equivalent to the Logout Behavior found in the OAuth2 configuration.
    * `default_verification_key_id` - (Optional, Deprecated) The unique Id of the Key used to verify the signature if the public key cannot be determined by the KeyInfo element when using POST bindings, or the key used to verify the signature when using HTTP Redirect bindings. In version 1.69.0 and above, use `verification_key_ids` instead. This field will continue to be populated with the first entry in `verification_key_ids` for backward compatibility, so removing it from your configuration no longer clears it. Set `verification_key_ids` instead. Conflicts with `verification_key_ids`. See the [1.69.0 Key Configuration Migration Guide](https://fusionauth.io/docs/operate/troubleshooting/1-69-0-migration-guide#fusionauth-as-a-saml-idp).
    * `key_id` - (Optional) The unique Id of the Key used to sign the SAML Logout response.
    * `require_signed_requests` - (Optional) Set this parameter equal to true to require the SAML v2 Service Provider to sign the Logout request. When this value is true all Logout requests missing a signature will be rejected.
    * `single_logout` - (Optional)
      * `enabled` - (Optional) Whether or not SAML Single Logout for this SAML IdP is enabled.
      * `key_id` - (Optional) The unique Id of the Key used to sign the SAML Single Logout response.
      * `url` - (Optional) The URL at which you want to receive the LogoutRequest from FusionAuth.
      * `xml_signature_canonicalization_method` - (Optional) The XML signature canonicalization method used when digesting and signing the SAML Single Logout response. Unfortunately, many service providers do not correctly implement the XML signature specifications and force a specific canonicalization method. This setting allows you to change the canonicalization method to match the service provider. Often, service providers don’t even document their required method. You might need to contact enterprise support at the service provider to figure out what method they use.
    * `verification_key_ids` - (Optional) The verification keys used to verify a signature when the SAML v2 Service Provider is using HTTP Redirect Bindings OR HTTP POST Bindings. If a KeyInfo element is found, Key Master will be used to resolve the key but the key must still be included in this list. This parameter or `default_verification_key_id` is required when `require_signed_requests` is set to true. The first entry is the default verification key. Conflicts with `default_verification_key_id`. Requires FusionAuth 1.69.0 or later.
    * `xml_signature_canonicalization_method` - (Optional) The XML signature canonicalization method used when digesting and signing the SAML Logout response. Unfortunately, many service providers do not correctly implement the XML signature specifications and force a specific canonicalization method. This setting allows you to change the canonicalization method to match the service provider. Often, service providers don’t even document their required method. You might need to contact enterprise support at the service provider to figure out what method they use.
  * `logout_url` - (Optional) The URL that the browser is taken to after the user logs out of the SAML service provider. Often service providers need this URL in order to correctly hook up single-logout. Note that FusionAuth does not support the SAML single-logout profile because most service providers to not support it properly.
  * `required_signed_requests` - (Optional) If set to true, will force verification through the key store.
  * `verification_key_ids` - (Optional) The verification keys used to verify a signature when the SAML v2 Service Provider is using HTTP Redirect Bindings OR HTTP POST Bindings. If a KeyInfo element is found, Key Master will be used to resolve the key but the key must still be included in this list. This parameter or `default_verification_key_id` is required when `required_signed_requests` is set to true. The first entry is the default verification key. Conflicts with `default_verification_key_id`. Requires FusionAuth 1.69.0 or later.
  * `xml_signature_canonicalization_method` - (Optional) The XML signature canonicalization method used when digesting and signing the SAML response. Unfortunately, many service providers do not correctly implement the XML signature specifications and force a specific canonicalization method. This setting allows you to change the canonicalization method to match the service provider. Often, service providers don’t even document their required method. You might need to contact enterprise support at the service provider to figure out what method they use.
  * `xml_signature_location` - (Optional) The location to place the XML signature when signing a successful SAML response.
* `state` - (Computed) The current state of this Application.
* `tenant_id` - (Optional) The Id of the Tenant that this Application belongs to. This is required unnless the `universal_configuration.universal` field is set to true, in which case the Application will be a universal application and will not belong to a Tenant.
* `theme_id` - (Optional) The unique Id of the theme to be used to style the login page and other end user templates.
* `universal_configuration` - (Optional)
  * `universal` - (Optional) Indicates if this application is a universal application.
* `verification_email_template_id` - (Optional) The Id of the Email Template that is used to send the Registration Verification emails to users. If the `verify_registration` field is true this field is required.
* `verification_strategy` - (Optional) The process by which the user will verify their email address. Possible values are `ClickableLink` or `FormField`
* `verify_registration` - (Optional) Whether or not registrations to this Application may be verified. When this is set to true the `verification_email_template_id` parameter is also required.
* `unverified_behavior` - (Optional) The behavior of the application when a user is not verified. Possible values are `Allow` or  `Gated`. The default value is `Allow`.
* `webauthn_configuration` - (Optional)
  * `bootstrap_workflow_enabled` - (Optional) Indicates if this application enables WebAuthn workflows based on the configuration defined here or the Tenant WebAuthn configuration. If this is false, WebAuthn workflows will be enabled based on the Tenant configuration. If true, WebAuthn workflows will be enabled according to the configuration of this application.
  * `enabled` - (Optional) Whether the WebAuthn bootstrap workflow is enabled for this application. This overrides the tenant configuration. Has no effect if `webauthn_configuration.enabled` is false.
  * `reauthentication_workflow_enabled` - (Optional) Whether the WebAuthn reauthentication workflow is enabled for this application. This overrides the tenant configuration. Has no effect if `webauthn_configuration.enabled` is false.
