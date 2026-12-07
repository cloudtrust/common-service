package configuration

import "encoding/json"

// Constants
const (
	CheckKeyIDNow          = "IDNow"
	CheckKeyIDNowAutoIdent = "IDNowAutoIdent"
	CheckKeyPhysical       = "physical-check"
)

var (
	// AvailableCheckKeys lists all available check keys for RealmAdminConfiguration
	AvailableCheckKeys = []string{CheckKeyIDNow, CheckKeyPhysical, CheckKeyIDNowAutoIdent}
)

// RealmConfiguration struct. APISelfAccountEditingEnabled replaces former field APISelfMailEditingEnabled
type RealmConfiguration struct {
	DefaultClientID                         *string           `json:"default_client_id,omitempty"`
	DefaultRedirectURI                      *string           `json:"default_redirect_uri,omitempty"`
	APISelfAuthenticatorDeletionEnabled     *bool             `json:"api_self_authenticator_deletion_enabled,omitempty"`
	APISelfPasswordChangeEnabled            *bool             `json:"api_self_password_change_enabled,omitempty"`
	DeprecatedAPISelfMailEditingEnabled     *bool             `json:"api_self_mail_editing_enabled,omitempty"`
	APISelfAccountEditingEnabled            *bool             `json:"api_self_account_editing_enabled,omitempty"`
	APISelfAccountDeletionEnabled           *bool             `json:"api_self_account_deletion_enabled,omitempty"`
	APISelfIDPLinksManagementEnabled        *bool             `json:"api_self_idplinks_management_enabled,omitempty"`
	APISelfInitialPasswordDefinitionAllowed *bool             `json:"api_self_initial_password_definition_allowed,omitempty"`
	ShowAuthenticatorsTab                   *bool             `json:"show_authenticators_tab,omitempty"`
	ShowPasswordTab                         *bool             `json:"show_password_tab,omitempty"`
	ShowProfileTab                          *bool             `json:"show_profile_tab,omitempty"`
	ShowMailEditing                         *bool             `json:"show_mail_editing,omitempty"`
	ShowAccountDeletionButton               *bool             `json:"show_account_deletion_button,omitempty"`
	ShowIDPLinksTab                         *bool             `json:"show_idplinks_tab,omitempty"`
	PasskeysEnabled                         *bool             `json:"passkeys_enabled,omitempty"`
	SelfServiceDefaultTab                   *string           `json:"self_service_default_tab,omitempty"`
	AllowedBackURL                          *string           `json:"allowed_back_url,omitempty"` // DEPRECATED
	AllowedBackURLs                         []string          `json:"allowed_back_urls,omitempty"`
	IdentificationURL                       *string           `json:"identification_url,omitempty"`
	SponsorIdentificationURLs               map[string]string `json:"sponsor_identification_urls,omitempty"`

	RedirectCancelledRegistrationURL  *string  `json:"redirect_cancelled_registration_url,omitempty"`
	RedirectSuccessfulRegistrationURL *string  `json:"redirect_successful_registration_url,omitempty"`
	OnboardingRedirectURI             *string  `json:"onboarding_redirect_uri,omitempty"`
	OnboardingClientID                *string  `json:"onboarding_client_id,omitempty"`
	SelfRegisterGroupNames            []string `json:"self_register_group_names,omitempty"`
	OnboardingUserEditingEnabled      *bool    `json:"onboarding_user_editing_enabled,omitempty"`

	BarcodeType *string `json:"barcode_type"`
}

// RealmAdminConfiguration struct
type RealmAdminConfiguration struct {
	Mode                                           *string         `json:"mode"`
	AvailableChecks                                map[string]bool `json:"available-checks,omitempty"`
	SelfRegisterEnabled                            *bool           `json:"self_register_enabled"`
	RegisterTheme                                  *string         `json:"register_theme,omitempty"`
	SseTheme                                       *string         `json:"sse_theme,omitempty"`
	BoTheme                                        *string         `json:"bo_theme,omitempty"`
	SignerTheme                                    *string         `json:"signer_theme,omitempty"`
	NeedVerifiedContact                            *bool           `json:"need_verified_contact,omitempty"`
	NeedVerifiedContactAuxiliary                   *bool           `json:"need_verified_contact_auxiliary,omitempty"`
	ConsentRequiredSocial                          *bool           `json:"consent_required,omitempty"`
	ConsentRequiredCorporate                       *bool           `json:"consent_required_corp,omitempty"`
	ConsentRequiredCorporateAuxiliary              *bool           `json:"consent_required_corporate_auxiliary,omitempty"`
	AccreditationRenewalWindowDays                 *int            `json:"accreditation_renewal_window_days"`
	AuthenticatorValidity                          *string         `json:"authenticator_validity,omitempty"`
	AuthenticatorRenewalWindowDays                 *int            `json:"authenticator_renewal_window_days,omitempty"`
	VideoIdentificationVoucherEnabled              *bool           `json:"video_identification_voucher_enabled"`
	VideoIdentificationAccountingEnabled           *bool           `json:"video_identification_accounting_enabled"`
	VideoIdentificationPrepaymentRequired          *bool           `json:"video_identification_prepayment_required"`
	AuxiliaryVideoIdentificationVoucherEnabled     *bool           `json:"auxiliary_video_identification_voucher_enabled"`
	AuxiliaryVideoIdentificationAccountingEnabled  *bool           `json:"auxiliary_video_identification_accounting_enabled"`
	AuxiliaryVideoIdentificationPrepaymentRequired *bool           `json:"auxiliary_video_identification_prepayment_required"`
	AutoIdentificationVoucherEnabled               *bool           `json:"auto_identification_voucher_enabled"`
	AutoIdentificationAccountingEnabled            *bool           `json:"auto_identification_accounting_enabled"`
	AutoIdentificationPrepaymentRequired           *bool           `json:"auto_identification_prepayment_required"`
	VideoIdentificationAllowedRoles                []string        `json:"video_identification_allowed_roles,omitempty"`
	AuxiliaryVideoIdentificationAllowedRoles       []string        `json:"auxiliary_video_identification_allowed_roles,omitempty"`
	AutoIdentificationAllowedRoles                 []string        `json:"auto_identification_allowed_roles,omitempty"`
	PhysicalIdentificationAllowedRoles             []string        `json:"physical_identification_allowed_roles,omitempty"`
	AuxiliaryPhysicalIdentificationAllowedRoles    []string        `json:"auxiliary_physical_identification_allowed_roles,omitempty"`
	VoucherAbuseCounterButtonEnabled               *bool           `json:"voucher_abuse_counter_button_enabled"`
	OnboardingStatusEnabled                        *bool           `json:"onboarding_status_enabled"`
	AutoGeneratedUsernameEnabled                   *bool           `json:"auto_generated_username_enabled"`
	AutoGeneratedUsernameToggleEnabled             *bool           `json:"auto_generated_username_toggle_enabled"`
	RegisterMode                                   *string         `json:"register_mode,omitempty"`
	BOExternalIDPManagementEnabled                 *bool           `json:"bo_external_idp_management_enabled"`
}

// Authorization struct
type Authorization struct {
	RealmID         *string `json:"realm_id"`
	GroupName       *string `json:"group_id"`
	Action          *string `json:"action"`
	TargetRealmID   *string `json:"target_realm_id,omitempty"`
	TargetGroupName *string `json:"target_group_name,omitempty"`
}

// ThemeConfiguration struct
type ThemeConfiguration struct {
	RealmName    *string                     `json:"realm_name,omitempty"`
	Settings     *ThemeConfigurationSettings `json:"settings,omitempty"`
	Translations map[string]any              `json:"translations,omitempty"`
	Logo         []byte                      `json:"logo,omitempty"`
	Favicon      []byte                      `json:"favicon,omitempty"`
}

// ThemeConfigurationSettings struct
type ThemeConfigurationSettings struct {
	Color      *string `json:"color,omitempty"`
	MenuTheme  *string `json:"menu_theme,omitempty"`
	FontFamily *string `json:"font_family,omitempty"`
}

// RealmContextKey struct
type RealmContextKey struct {
	ID                string
	Label             string
	IdentitiesRealm   string
	CustomerRealm     string
	Config            ContextKeyConfiguration
	IsRegisterDefault bool
}

// ContextKeyConfiguration struct
type ContextKeyConfiguration struct {
	IdentificationURI *string                      `json:"identification-uri"`
	Onboarding        *ContextKeyConfOnboarding    `json:"onboarding"`
	Accreditation     *ContextKeyConfAccreditation `json:"accreditation"`
	AutoVoucher       *ContextKeyConfAutovoucher   `json:"autovoucher"`
	IDNow             *ContextKeyConfIDNow         `json:"idnow"`
}

// ContextKeyConfOnboarding struct
type ContextKeyConfOnboarding struct {
	ClientID       *string `json:"client-id"`
	RedirectURI    *string `json:"redirect-uri"`
	IsRedirectMode *bool   `json:"redirect-mode"`
}

// ContextKeyConfAccreditation struct
type ContextKeyConfAccreditation struct {
	EmailThemeRealm *string `json:"email-theme-realm"`
	Sponsors        *string `json:"sponsors"`
}

// ContextKeyConfAutovoucher struct
type ContextKeyConfAutovoucher struct {
	ServiceType            *string `json:"service-type"`
	Validity               *string `json:"validity"`
	AccreditationRequested *string `json:"accreditation-requested"`
	BilledRealm            *string `json:"billed-realm"`
}

// ContextKeyConfIDNow struct
type ContextKeyConfIDNow struct {
	DesktopRedirectURI *string `json:"desktop-redirect-uri"`
}

// NewRealmConfiguration returns the realm configuration from its JSON representation
func NewRealmConfiguration(confJSON string) (RealmConfiguration, error) {
	var conf RealmConfiguration
	var err = json.Unmarshal([]byte(confJSON), &conf)
	if err != nil {
		return conf, err
	}
	if conf.DeprecatedAPISelfMailEditingEnabled != nil && conf.APISelfAccountEditingEnabled == nil {
		conf.APISelfAccountEditingEnabled = conf.DeprecatedAPISelfMailEditingEnabled
	}
	conf.DeprecatedAPISelfMailEditingEnabled = nil
	return conf, nil
}

// NewRealmAdminConfiguration returns the realm admin configuration from its JSON representation
func NewRealmAdminConfiguration(configJSON string) (RealmAdminConfiguration, error) {
	var conf RealmAdminConfiguration
	var err = json.Unmarshal([]byte(configJSON), &conf)
	return conf, err
}

// NewContextKeyConfiguration returns the context key configuration from its JSON representation
func NewContextKeyConfiguration(configJSON string) (ContextKeyConfiguration, error) {
	var conf ContextKeyConfiguration
	var err = json.Unmarshal([]byte(configJSON), &conf)
	return conf, err
}
