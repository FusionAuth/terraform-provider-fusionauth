package fusionauth

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/FusionAuth/go-client/pkg/fusionauth"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
)

type OpenIDConnectIdentityProviderBody struct {
	IdentityProvider fusionauth.OpenIdConnectIdentityProvider `json:"identityProvider"`
}

type OpenIDAppConfig struct {
	ButtonImageURL     string          `json:"buttonImageURL,omitempty"`
	ButtonText         string          `json:"buttonText,omitempty"`
	OAuth2             OAuth2AppConfig `json:"oauth2,omitempty"`
	CreateRegistration bool            `json:"createRegistration"`
	Enabled            bool            `json:"enabled"`
}

type OAuth2AppConfig struct {
	ClientID     string `json:"client_id,omitempty"`
	ClientSecret string `json:"client_secret,omitempty"`
	Scope        string `json:"scope,omitempty"`
}

func newIDPOpenIDConnect() *schema.Resource {
	return &schema.Resource{
		CreateContext: createOpenIDConnect,
		ReadContext:   readOpenIDConnect,
		UpdateContext: updateOpenIDConnect,
		DeleteContext: deleteIdentityProvider,
		Schema: map[string]*schema.Schema{
			"idp_id": {
				Type:         schema.TypeString,
				Optional:     true,
				Description:  "The ID to use for the new identity provider. If not specified a secure random UUID will be generated.",
				ValidateFunc: validation.IsUUID,
				ForceNew:     true,
			},
			"attribute_mappings": {
				Type:        schema.TypeMap,
				Optional:    true,
				Description: "A map of Identity Provider claim or response values to FusionAuth user attributes or registration fields.",
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"application_configuration": {
				Optional:    true,
				Type:        schema.TypeSet,
				Description: "The configuration for each Application that the identity provider is enabled for.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"application_id": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.IsUUID,
						},
						"button_image_url": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "This is an optional Application specific override for the top level button image URL.",
						},
						"button_text": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "This is an optional Application specific override for the top level button text.",
						},
						"oauth2_client_id": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "This is an optional Application specific override for the top level client id.",
						},
						"oauth2_client_secret": {
							Type:        schema.TypeString,
							Optional:    true,
							Sensitive:   true,
							Description: "This is an optional Application specific override for the top level client secret.",
						},
						"create_registration": {
							Type:        schema.TypeBool,
							Optional:    true,
							Default:     true,
							Description: "Determines if a UserRegistration is created for the User automatically or not. If a user doesn’t exist in FusionAuth and logs in through an identity provider, this boolean controls whether or not FusionAuth creates a registration for the User in the Application they are logging into.",
						},
						"enabled": {
							Type:        schema.TypeBool,
							Optional:    true,
							Default:     false,
							Description: "Determines if this identity provider is enabled for the Application specified by the applicationId key.",
						},
						"oauth2_scope": {
							Type:        schema.TypeString,
							Optional:    true,
							Description: "This is an optional Application specific override for for the top level scope.",
						},
					},
				},
			},
			"button_image_url": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The top-level button image (URL) to use on the FusionAuth login page for this Identity Provider.",
			},
			"button_text": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The top-level button text to use on the FusionAuth login page for this Identity Provider.",
			},
			"debug": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Determines if debug is enabled for this provider. When enabled, each time this provider is invoked to reconcile a login an Event Log will be created.",
			},
			"domains": {
				Type:        schema.TypeSet,
				Elem:        &schema.Schema{Type: schema.TypeString},
				Optional:    true,
				Description: "This is an optional list of domains that this OpenID Connect provider should be used for. This converts the FusionAuth login form to a domain-based login form. This type of form first asks the user for their email. FusionAuth then uses their email to determine if an OpenID Connect identity provider should be used. If an OpenID Connect provider should be used, the browser is redirected to the authorization endpoint of that identity provider. Otherwise, the password field is revealed on the form so that the user can login using FusionAuth.",
			},
			"enabled": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Determines if this provider is enabled. If it is false then it will be disabled globally.",
			},
			"lambda_reconcile_id": {
				Type:         schema.TypeString,
				Optional:     true,
				Description:  "The unique Id of the lambda to used during the user reconcile process to map custom claims from the external identity provider to the FusionAuth user.",
				ValidateFunc: validation.IsUUID,
			},
			"linking_strategy": newLinkingStrategySchema("OpenID Connect"),
			"name": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The name of the provider. This is only used for display purposes.",
			},
			"oauth2_authorization_endpoint": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The top-level authorization endpoint for the OpenID Connect identity provider. You can leave this blank if you provide the issuer field, which will be used to make a request to the OpenID Connect .well-known endpoint in order to dynamically resolve the authorization endpoint. If you provide an issuer then this field will be ignored.",
			},
			"oauth2_client_id": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The top-level client id for your Application.",
			},
			"oauth2_client_secret": {
				Type:          schema.TypeString,
				Optional:      true,
				Sensitive:     true,
				Description:   "The top-level client secret to use with the OpenID Connect identity provider.",
				ConflictsWith: []string{"oauth2_client_secret_wo"},
			},
			"oauth2_client_secret_wo": {
				Type:             schema.TypeString,
				Optional:         true,
				Sensitive:        true,
				WriteOnly:        true,
				DiffSuppressFunc: suppressWriteOnlyDiff,
				Description:      "The top-level client secret to use with the OpenID Connect identity provider, as a write-only argument that is not stored in state. Requires Terraform 1.11 or later.",
				ConflictsWith:    []string{"oauth2_client_secret"},
				RequiredWith:     []string{"oauth2_client_secret_wo_version"},
			},
			"oauth2_client_secret_wo_version": {
				Type:         schema.TypeInt,
				Optional:     true,
				Description:  "The version of `oauth2_client_secret_wo`. Change this value to update the client secret when nothing else about the identity provider has changed.",
				RequiredWith: []string{"oauth2_client_secret_wo"},
				ValidateFunc: validation.IntAtLeast(1),
			},
			"oauth2_client_authentication_method": {
				Type:     schema.TypeString,
				Optional: true,
				ValidateFunc: validation.StringInSlice([]string{
					"client_secret_basic",
					"client_secret_post",
					"none",
				}, false),
				Default:     "client_secret_basic",
				Description: "The client authentication method to use with the OpenID Connect identity provider.",
			},
			"oauth2_email_claim": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "email",
				Description: "An optional configuration to modify the expected name of the claim returned by the IdP that contains the email address.",
			},
			"oauth2_email_verified_claim": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "email_verified",
				Description: "An optional configuration to modify the expected name of the claim returned by the IdP that indicates if the email is verified.",
			},
			"oauth2_unique_id_claim": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "id",
				Description: "An optional configuration to modify the expected name of the claim returned by the IdP that contains the user Id.",
			},
			"oauth2_username_claim": {
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "preferred_username",
				Description: "An optional configuration to modify the expected name of the claim returned by the IdP that contains the username.",
			},
			"oauth2_issuer": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The top-level issuer URI for the OpenID Connect identity provider. If this is provided, the authorization endpoint, token endpoint and userinfo endpoint will all be resolved using the issuer URI plus /.well-known/openid-configuration.",
			},
			"oauth2_scope": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The top-level scope that you are requesting from the OpenID Connect identity provider.",
			},
			"oauth2_token_endpoint": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The top-level token endpoint for the OpenID Connect identity provider. You can leave this blank if you provide the issuer field, which will be used to make a request to the OpenID Connect .well-known endpoint in order to dynamically resolve the token endpoint. If you provide an issuer then this field will be ignored.",
			},
			"oauth2_user_info_endpoint": {
				Type:        schema.TypeString,
				Optional:    true,
				Description: "The top-level userinfo endpoint for the OpenID Connect identity provider. You can leave this blank if you provide the issuer field, which will be used to make a request to the OpenID Connect .well-known endpoint in order to dynamically resolve the userinfo endpoint. If you provide an issuer then this field will be ignored.",
			},
			"post_request": {
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
				Description: "Set this value equal to true if you wish to use POST bindings with this OpenID Connect identity provider. The default value of false means that a redirect binding which uses a GET request will be used.",
			},
			"source": {
				Type:         schema.TypeString,
				Optional:     true,
				Computed:     true,
				ForceNew:     true,
				ValidateFunc: validation.StringLenBetween(0, 191),
				Description:  "The source of this Identity Provider. The maximum length is 191 characters. This value is only used on create. If updated, a new Identity Provider will be created.",
			},
			"tenant_configuration": {
				Optional:    true,
				Type:        schema.TypeSet,
				Description: "The configuration for each Tenant that limits the number of links a user may have for a particular identity provider.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"tenant_id": {
							Type:         schema.TypeString,
							Optional:     true,
							ValidateFunc: validation.IsUUID,
						},
						"limit_user_link_count_enabled": {
							Type:        schema.TypeBool,
							Optional:    true,
							Default:     false,
							Description: "When enabled, the number of identity provider links a user may create is enforced by maximumLinks",
						},
						"limit_user_link_count_maximum_links": {
							Type:        schema.TypeInt,
							Optional:    true,
							Default:     42,
							Description: "Determines if this provider is enabled. If it is false then it will be disabled globally.",
						},
					},
				},
			},
			"tenant_id": {
				Type:         schema.TypeString,
				Optional:     true,
				ForceNew:     true,
				Description:  "The unique Id of the Tenant. Providing a value creates an identity provider scoped to the specified tenant, otherwise a global identity provider is created. Tenant-scoped identity providers can only be used to authenticate in the context of the specified tenant. Global identity providers can be used with any tenant. This value cannot be updated after creation and requires recreating the resource to change.",
				ValidateFunc: validation.IsUUID,
			},
		},
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
	}
}

func buildOpenIDConnect(data *schema.ResourceData) OpenIDConnectIdentityProviderBody {
	o := fusionauth.OpenIdConnectIdentityProvider{
		ButtonImageURL: data.Get("button_image_url").(string),
		ButtonText:     data.Get("button_text").(string),
		BaseIdentityProvider: fusionauth.BaseIdentityProvider{
			AttributeMappings: intMapToStringMap(data.Get("attribute_mappings").(map[string]interface{})),
			Debug:             data.Get("debug").(bool),
			Enableable:        buildEnableable("enabled", data),
			LambdaConfiguration: fusionauth.ProviderLambdaConfiguration{
				ReconcileId: data.Get("lambda_reconcile_id").(string),
			},
			LinkingStrategy: fusionauth.IdentityProviderLinkingStrategy(data.Get("linking_strategy").(string)),
			Name:            data.Get("name").(string),
			Source:          data.Get("source").(string),
			TenantId:        data.Get("tenant_id").(string),
			Type:            fusionauth.IdentityProviderType_OpenIDConnect,
		},
		PostRequest: data.Get("post_request").(bool),
		Domains:     handleStringSlice("domains", data),
		Oauth2: fusionauth.IdentityProviderOauth2Configuration{
			AuthorizationEndpoint: data.Get("oauth2_authorization_endpoint").(string),
			ClientId:              data.Get("oauth2_client_id").(string),
			ClientSecret:          data.Get("oauth2_client_secret").(string),
			ClientAuthenticationMethod: fusionauth.ClientAuthenticationMethod(
				data.Get(
					"oauth2_client_authentication_method",
				).(string)),
			EmailClaim:         data.Get("oauth2_email_claim").(string),
			EmailVerifiedClaim: data.Get("oauth2_email_verified_claim").(string),
			Issuer:             data.Get("oauth2_issuer").(string),
			Scope:              data.Get("oauth2_scope").(string),
			TokenEndpoint:      data.Get("oauth2_token_endpoint").(string),
			UniqueIdClaim:      data.Get("oauth2_unique_id_claim").(string),
			UserinfoEndpoint:   data.Get("oauth2_user_info_endpoint").(string),
			UsernameClaim:      data.Get("oauth2_username_claim").(string),
		},
	}

	o.ApplicationConfiguration = buildOpenIDAppConfig("application_configuration", data)
	o.TenantConfiguration = buildTenantConfiguration(data)

	return OpenIDConnectIdentityProviderBody{IdentityProvider: o}
}

func buildOpenIDAppConfig(key string, data *schema.ResourceData) map[string]interface{} {
	m := make(map[string]interface{})
	s := data.Get(key)
	set, ok := s.(*schema.Set)
	if !ok {
		return m
	}
	l := set.List()
	for _, x := range l {
		ac := x.(map[string]interface{})
		aid := ac["application_id"].(string)
		oc := OpenIDAppConfig{
			ButtonImageURL:     ac["button_image_url"].(string),
			ButtonText:         ac["button_text"].(string),
			CreateRegistration: ac["create_registration"].(bool),
			Enabled:            ac["enabled"].(bool),
			OAuth2: OAuth2AppConfig{
				ClientID:     ac["oauth2_client_id"].(string),
				ClientSecret: ac["oauth2_client_secret"].(string),
				Scope:        ac["oauth2_scope"].(string),
			},
		}
		m[aid] = oc
	}
	return m
}

func createOpenIDConnect(_ context.Context, data *schema.ResourceData, i interface{}) diag.Diagnostics {
	o := buildOpenIDConnect(data)

	clientSecret, diags := getWriteOnlyString(data, "oauth2_client_secret_wo")
	if diags.HasError() {
		return diags
	}
	if clientSecret != "" {
		o.IdentityProvider.Oauth2.ClientSecret = clientSecret
	}

	b, err := json.Marshal(o)
	if err != nil {
		return diag.FromErr(err)
	}

	client := i.(Client)
	bb, err := createIdentityProvider(b, client, data.Get("idp_id").(string))
	if err != nil {
		return diag.FromErr(err)
	}

	err = json.Unmarshal(bb, &o)
	if err != nil {
		return diag.FromErr(err)
	}

	data.SetId(o.IdentityProvider.Id)
	return nil
}

func readOpenIDConnect(_ context.Context, data *schema.ResourceData, i interface{}) diag.Diagnostics {
	client := i.(Client)
	b, err := readIdentityProvider(data.Id(), client)
	if err != nil {
		if err.Error() == NotFoundError {
			data.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	var ipb OpenIDConnectIdentityProviderBody
	_ = json.Unmarshal(b, &ipb)

	return buildResourceFromOpenIDConnect(ipb.IdentityProvider, data)
}

func buildResourceFromOpenIDConnect(o fusionauth.OpenIdConnectIdentityProvider, data *schema.ResourceData) diag.Diagnostics {
	if err := data.Set("attribute_mappings", o.AttributeMappings); err != nil {
		return diag.Errorf("idpOpenIDConnect.attribute_mappings: %s", err.Error())
	}
	if err := data.Set("button_image_url", o.ButtonImageURL); err != nil {
		return diag.Errorf("idpOpenIDConnect.button_image_url: %s", err.Error())
	}
	if err := data.Set("button_text", o.ButtonText); err != nil {
		return diag.Errorf("idpOpenIDConnect.button_text: %s", err.Error())
	}
	if err := data.Set("debug", o.Debug); err != nil {
		return diag.Errorf("idpOpenIDConnect.debug: %s", err.Error())
	}
	if err := data.Set("domains", o.Domains); err != nil {
		return diag.Errorf("idpOpenIDConnect.domains: %s", err.Error())
	}
	if err := data.Set("enabled", o.Enabled); err != nil {
		return diag.Errorf("idpOpenIDConnect.enabled: %s", err.Error())
	}
	if err := data.Set("lambda_reconcile_id", o.LambdaConfiguration.ReconcileId); err != nil {
		return diag.Errorf("idpOpenIDConnect.lambda_reconcile_id: %s", err.Error())
	}
	if err := data.Set("linking_strategy", o.LinkingStrategy); err != nil {
		return diag.Errorf("idpOpenIDConnect.linking_strategy: %s", err.Error())
	}
	if err := data.Set("name", o.Name); err != nil {
		return diag.Errorf("idpOpenIDConnect.name: %s", err.Error())
	}
	if err := data.Set("oauth2_authorization_endpoint", o.Oauth2.AuthorizationEndpoint); err != nil {
		return diag.Errorf("idpOpenIDConnect.oauth2_authorization_endpoint: %s", err.Error())
	}
	if err := data.Set("oauth2_client_id", o.Oauth2.ClientId); err != nil {
		return diag.Errorf("idpOpenIDConnect.oauth2_client_id: %s", err.Error())
	}
	clientSecret := o.Oauth2.ClientSecret
	if data.Get("oauth2_client_secret_wo_version").(int) != 0 {
		clientSecret = ""
	}
	if err := data.Set("oauth2_client_secret", clientSecret); err != nil {
		return diag.Errorf("idpOpenIDConnect.oauth2_client_secret: %s", err.Error())
	}
	if err := data.Set("oauth2_client_authentication_method", o.Oauth2.ClientAuthenticationMethod); err != nil {
		return diag.Errorf("idpOpenIDConnect.oauth2_client_authentication_method: %s", err.Error())
	}
	if err := data.Set("oauth2_email_claim", o.Oauth2.EmailClaim); err != nil {
		return diag.Errorf("idpOpenIDConnect.oauth2_email_claim: %s", err.Error())
	}
	if err := data.Set("oauth2_email_verified_claim", o.Oauth2.EmailVerifiedClaim); err != nil {
		return diag.Errorf("idpOpenIDConnect.oauth2_email_verified_claim: %s", err.Error())
	}
	if err := data.Set("oauth2_unique_id_claim", o.Oauth2.UniqueIdClaim); err != nil {
		return diag.Errorf("idpOpenIDConnect.oauth2_unique_id_claim: %s", err.Error())
	}
	if err := data.Set("oauth2_username_claim", o.Oauth2.UsernameClaim); err != nil {
		return diag.Errorf("idpOpenIDConnect.oauth2_username_claim: %s", err.Error())
	}
	if err := data.Set("oauth2_issuer", o.Oauth2.Issuer); err != nil {
		return diag.Errorf("idpOpenIDConnect.oauth2_issuer: %s", err.Error())
	}
	if err := data.Set("oauth2_scope", o.Oauth2.Scope); err != nil {
		return diag.Errorf("idpOpenIDConnect.oauth2_scope: %s", err.Error())
	}
	if err := data.Set("oauth2_token_endpoint", o.Oauth2.TokenEndpoint); err != nil {
		return diag.Errorf("idpOpenIDConnect.oauth2_token_endpoint: %s", err.Error())
	}
	if err := data.Set("oauth2_user_info_endpoint", o.Oauth2.UserinfoEndpoint); err != nil {
		return diag.Errorf("idpOpenIDConnect.oauth2_user_info_endpoint: %s", err.Error())
	}
	if err := data.Set("post_request", o.PostRequest); err != nil {
		return diag.Errorf("idpOpenIDConnect.post_request: %s", err.Error())
	}
	if err := data.Set("source", o.Source); err != nil {
		return diag.Errorf("idpOpenIDConnect.source: %s", err.Error())
	}
	if err := data.Set("tenant_id", o.TenantId); err != nil {
		return diag.Errorf("idpOpenIDConnect.tenant_id: %s", err.Error())
	}

	// Since this is coming down as an interface and would end up being map[string]interface{}
	// with one of the values being map[string]interface{}
	b, _ := json.Marshal(o.ApplicationConfiguration)
	m := make(map[string]OpenIDAppConfig)
	_ = json.Unmarshal(b, &m)

	ac := make([]map[string]interface{}, 0, len(o.ApplicationConfiguration))
	for k, v := range m {
		ac = append(ac, map[string]interface{}{
			"application_id":       k,
			"button_image_url":     v.ButtonImageURL,
			"button_text":          v.ButtonText,
			"oauth2_client_id":     v.OAuth2.ClientID,
			"oauth2_client_secret": v.OAuth2.ClientSecret,
			"create_registration":  v.CreateRegistration,
			"enabled":              v.Enabled,
			"oauth2_scope":         v.OAuth2.Scope,
		})
	}
	if err := data.Set("application_configuration", ac); err != nil {
		return diag.Errorf("idpOpenIDConnect.application_configuration: %s", err.Error())
	}

	tc := buildTenantConfigurationResource(o.TenantConfiguration)
	if err := data.Set("tenant_configuration", tc); err != nil {
		return diag.Errorf("idpOpenIDConnect.tenant_configuration: %s", err.Error())
	}

	return nil
}

func updateOpenIDConnect(_ context.Context, data *schema.ResourceData, i interface{}) diag.Diagnostics {
	o := buildOpenIDConnect(data)

	// The identity provider is replaced on update, so the secret has to be sent every time.
	clientSecret, diags := getWriteOnlyString(data, "oauth2_client_secret_wo")
	if diags.HasError() {
		return diags
	}
	if clientSecret != "" {
		o.IdentityProvider.Oauth2.ClientSecret = clientSecret
	}

	b, err := json.Marshal(o)
	if err != nil {
		return diag.FromErr(err)
	}

	client := i.(Client)
	bb, err := updateIdentityProvider(b, data.Id(), client)
	if err != nil {
		if data.HasChange("linking_strategy") && strings.Contains(err.Error(), "unexpected status code: 400(") {
			return identityProviderLinkingStrategyUpdateWarning()
		}
		return diag.FromErr(err)
	}

	err = json.Unmarshal(bb, &o)
	if err != nil {
		return diag.FromErr(err)
	}

	data.SetId(o.IdentityProvider.Id)
	return nil
}
