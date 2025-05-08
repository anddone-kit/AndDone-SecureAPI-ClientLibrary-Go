# PFEndorsementRequestQuotePoliciesInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PolicyId** | Pointer to **string** | This denotes the policy identifier. | [optional] 
**Premium** | **float32** | This denotes the premium amount. | 
**Down** | Pointer to **float32** | This denotes the down amount. | [optional] 
**DownPercent** | Pointer to **float32** | This denotes the down percentage. | [optional] 
**Fee** | Pointer to **float32** | This denotes the fee amount. | [optional] 
**Tax** | Pointer to **float32** | This denotes the tax amount. | [optional] 
**PolicyNumber** | Pointer to **string** | This denotes the policy number. | [optional] 
**Company** | Pointer to [**PFEndorsementRequestQuotePoliciesInnerCompany**](PFEndorsementRequestQuotePoliciesInnerCompany.md) |  | [optional] 
**Ga** | Pointer to [**PFEndorsementRequestQuotePoliciesInnerGa**](PFEndorsementRequestQuotePoliciesInnerGa.md) |  | [optional] 
**Broker** | Pointer to [**PFEndorsementRequestQuotePoliciesInnerGa**](PFEndorsementRequestQuotePoliciesInnerGa.md) |  | [optional] 
**Coverage** | Pointer to **string** | This denotes the coverage and it is required if adding new policy. | [optional] 
**EffectiveDate** | **string** | This denotes the effective date. | 
**ExpirationDate** | **string** | This denotes the expiration date and it is required if adding new policy. | 
**Term** | Pointer to **float32** | This denotes the number of terms. | [optional] 
**MinimumEarned** | Pointer to **float32** | This denotes the minimum earned amount. | [optional] 
**MinimumEarnedPercent** | Pointer to **float32** | This denotes the minimum earned percent. | [optional] 
**Auditable** | Pointer to **bool** | This denotes the flag if it is auditable or not. | [optional] 
**CancelDays** | Pointer to **string** | This denotes the cancel days. | [optional] 
**LossPayeeRequested** | Pointer to **bool** | This denotes the flag of loss payee requested. | [optional] 
**MinimumLiability** | Pointer to **float32** | This denotes the minimum liability. | [optional] 
**MaximumLiability** | Pointer to **float32** | This denotes the maximum liability. | [optional] 
**TotalPayFunding** | Pointer to [**[]PFEndorsementRequestQuotePoliciesInnerTotalPayFundingInner**](PFEndorsementRequestQuotePoliciesInnerTotalPayFundingInner.md) |  | [optional] 
**PolicyFee** | Pointer to [**[]PFEndorsementRequestQuotePoliciesInnerPolicyFeeInner**](PFEndorsementRequestQuotePoliciesInnerPolicyFeeInner.md) |  | [optional] 
**InvoiceNumber** | Pointer to **string** | This denotes the invoice number. | [optional] 

## Methods

### NewPFEndorsementRequestQuotePoliciesInner

`func NewPFEndorsementRequestQuotePoliciesInner(premium float32, effectiveDate string, expirationDate string, ) *PFEndorsementRequestQuotePoliciesInner`

NewPFEndorsementRequestQuotePoliciesInner instantiates a new PFEndorsementRequestQuotePoliciesInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPFEndorsementRequestQuotePoliciesInnerWithDefaults

`func NewPFEndorsementRequestQuotePoliciesInnerWithDefaults() *PFEndorsementRequestQuotePoliciesInner`

NewPFEndorsementRequestQuotePoliciesInnerWithDefaults instantiates a new PFEndorsementRequestQuotePoliciesInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPolicyId

`func (o *PFEndorsementRequestQuotePoliciesInner) GetPolicyId() string`

GetPolicyId returns the PolicyId field if non-nil, zero value otherwise.

### GetPolicyIdOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetPolicyIdOk() (*string, bool)`

GetPolicyIdOk returns a tuple with the PolicyId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicyId

`func (o *PFEndorsementRequestQuotePoliciesInner) SetPolicyId(v string)`

SetPolicyId sets PolicyId field to given value.

### HasPolicyId

`func (o *PFEndorsementRequestQuotePoliciesInner) HasPolicyId() bool`

HasPolicyId returns a boolean if a field has been set.

### GetPremium

`func (o *PFEndorsementRequestQuotePoliciesInner) GetPremium() float32`

GetPremium returns the Premium field if non-nil, zero value otherwise.

### GetPremiumOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetPremiumOk() (*float32, bool)`

GetPremiumOk returns a tuple with the Premium field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPremium

`func (o *PFEndorsementRequestQuotePoliciesInner) SetPremium(v float32)`

SetPremium sets Premium field to given value.


### GetDown

`func (o *PFEndorsementRequestQuotePoliciesInner) GetDown() float32`

GetDown returns the Down field if non-nil, zero value otherwise.

### GetDownOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetDownOk() (*float32, bool)`

GetDownOk returns a tuple with the Down field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDown

`func (o *PFEndorsementRequestQuotePoliciesInner) SetDown(v float32)`

SetDown sets Down field to given value.

### HasDown

`func (o *PFEndorsementRequestQuotePoliciesInner) HasDown() bool`

HasDown returns a boolean if a field has been set.

### GetDownPercent

`func (o *PFEndorsementRequestQuotePoliciesInner) GetDownPercent() float32`

GetDownPercent returns the DownPercent field if non-nil, zero value otherwise.

### GetDownPercentOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetDownPercentOk() (*float32, bool)`

GetDownPercentOk returns a tuple with the DownPercent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownPercent

`func (o *PFEndorsementRequestQuotePoliciesInner) SetDownPercent(v float32)`

SetDownPercent sets DownPercent field to given value.

### HasDownPercent

`func (o *PFEndorsementRequestQuotePoliciesInner) HasDownPercent() bool`

HasDownPercent returns a boolean if a field has been set.

### GetFee

`func (o *PFEndorsementRequestQuotePoliciesInner) GetFee() float32`

GetFee returns the Fee field if non-nil, zero value otherwise.

### GetFeeOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetFeeOk() (*float32, bool)`

GetFeeOk returns a tuple with the Fee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFee

`func (o *PFEndorsementRequestQuotePoliciesInner) SetFee(v float32)`

SetFee sets Fee field to given value.

### HasFee

`func (o *PFEndorsementRequestQuotePoliciesInner) HasFee() bool`

HasFee returns a boolean if a field has been set.

### GetTax

`func (o *PFEndorsementRequestQuotePoliciesInner) GetTax() float32`

GetTax returns the Tax field if non-nil, zero value otherwise.

### GetTaxOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetTaxOk() (*float32, bool)`

GetTaxOk returns a tuple with the Tax field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTax

`func (o *PFEndorsementRequestQuotePoliciesInner) SetTax(v float32)`

SetTax sets Tax field to given value.

### HasTax

`func (o *PFEndorsementRequestQuotePoliciesInner) HasTax() bool`

HasTax returns a boolean if a field has been set.

### GetPolicyNumber

`func (o *PFEndorsementRequestQuotePoliciesInner) GetPolicyNumber() string`

GetPolicyNumber returns the PolicyNumber field if non-nil, zero value otherwise.

### GetPolicyNumberOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetPolicyNumberOk() (*string, bool)`

GetPolicyNumberOk returns a tuple with the PolicyNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicyNumber

`func (o *PFEndorsementRequestQuotePoliciesInner) SetPolicyNumber(v string)`

SetPolicyNumber sets PolicyNumber field to given value.

### HasPolicyNumber

`func (o *PFEndorsementRequestQuotePoliciesInner) HasPolicyNumber() bool`

HasPolicyNumber returns a boolean if a field has been set.

### GetCompany

`func (o *PFEndorsementRequestQuotePoliciesInner) GetCompany() PFEndorsementRequestQuotePoliciesInnerCompany`

GetCompany returns the Company field if non-nil, zero value otherwise.

### GetCompanyOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetCompanyOk() (*PFEndorsementRequestQuotePoliciesInnerCompany, bool)`

GetCompanyOk returns a tuple with the Company field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCompany

`func (o *PFEndorsementRequestQuotePoliciesInner) SetCompany(v PFEndorsementRequestQuotePoliciesInnerCompany)`

SetCompany sets Company field to given value.

### HasCompany

`func (o *PFEndorsementRequestQuotePoliciesInner) HasCompany() bool`

HasCompany returns a boolean if a field has been set.

### GetGa

`func (o *PFEndorsementRequestQuotePoliciesInner) GetGa() PFEndorsementRequestQuotePoliciesInnerGa`

GetGa returns the Ga field if non-nil, zero value otherwise.

### GetGaOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetGaOk() (*PFEndorsementRequestQuotePoliciesInnerGa, bool)`

GetGaOk returns a tuple with the Ga field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetGa

`func (o *PFEndorsementRequestQuotePoliciesInner) SetGa(v PFEndorsementRequestQuotePoliciesInnerGa)`

SetGa sets Ga field to given value.

### HasGa

`func (o *PFEndorsementRequestQuotePoliciesInner) HasGa() bool`

HasGa returns a boolean if a field has been set.

### GetBroker

`func (o *PFEndorsementRequestQuotePoliciesInner) GetBroker() PFEndorsementRequestQuotePoliciesInnerGa`

GetBroker returns the Broker field if non-nil, zero value otherwise.

### GetBrokerOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetBrokerOk() (*PFEndorsementRequestQuotePoliciesInnerGa, bool)`

GetBrokerOk returns a tuple with the Broker field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBroker

`func (o *PFEndorsementRequestQuotePoliciesInner) SetBroker(v PFEndorsementRequestQuotePoliciesInnerGa)`

SetBroker sets Broker field to given value.

### HasBroker

`func (o *PFEndorsementRequestQuotePoliciesInner) HasBroker() bool`

HasBroker returns a boolean if a field has been set.

### GetCoverage

`func (o *PFEndorsementRequestQuotePoliciesInner) GetCoverage() string`

GetCoverage returns the Coverage field if non-nil, zero value otherwise.

### GetCoverageOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetCoverageOk() (*string, bool)`

GetCoverageOk returns a tuple with the Coverage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoverage

`func (o *PFEndorsementRequestQuotePoliciesInner) SetCoverage(v string)`

SetCoverage sets Coverage field to given value.

### HasCoverage

`func (o *PFEndorsementRequestQuotePoliciesInner) HasCoverage() bool`

HasCoverage returns a boolean if a field has been set.

### GetEffectiveDate

`func (o *PFEndorsementRequestQuotePoliciesInner) GetEffectiveDate() string`

GetEffectiveDate returns the EffectiveDate field if non-nil, zero value otherwise.

### GetEffectiveDateOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetEffectiveDateOk() (*string, bool)`

GetEffectiveDateOk returns a tuple with the EffectiveDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEffectiveDate

`func (o *PFEndorsementRequestQuotePoliciesInner) SetEffectiveDate(v string)`

SetEffectiveDate sets EffectiveDate field to given value.


### GetExpirationDate

`func (o *PFEndorsementRequestQuotePoliciesInner) GetExpirationDate() string`

GetExpirationDate returns the ExpirationDate field if non-nil, zero value otherwise.

### GetExpirationDateOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetExpirationDateOk() (*string, bool)`

GetExpirationDateOk returns a tuple with the ExpirationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpirationDate

`func (o *PFEndorsementRequestQuotePoliciesInner) SetExpirationDate(v string)`

SetExpirationDate sets ExpirationDate field to given value.


### GetTerm

`func (o *PFEndorsementRequestQuotePoliciesInner) GetTerm() float32`

GetTerm returns the Term field if non-nil, zero value otherwise.

### GetTermOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetTermOk() (*float32, bool)`

GetTermOk returns a tuple with the Term field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTerm

`func (o *PFEndorsementRequestQuotePoliciesInner) SetTerm(v float32)`

SetTerm sets Term field to given value.

### HasTerm

`func (o *PFEndorsementRequestQuotePoliciesInner) HasTerm() bool`

HasTerm returns a boolean if a field has been set.

### GetMinimumEarned

`func (o *PFEndorsementRequestQuotePoliciesInner) GetMinimumEarned() float32`

GetMinimumEarned returns the MinimumEarned field if non-nil, zero value otherwise.

### GetMinimumEarnedOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetMinimumEarnedOk() (*float32, bool)`

GetMinimumEarnedOk returns a tuple with the MinimumEarned field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumEarned

`func (o *PFEndorsementRequestQuotePoliciesInner) SetMinimumEarned(v float32)`

SetMinimumEarned sets MinimumEarned field to given value.

### HasMinimumEarned

`func (o *PFEndorsementRequestQuotePoliciesInner) HasMinimumEarned() bool`

HasMinimumEarned returns a boolean if a field has been set.

### GetMinimumEarnedPercent

`func (o *PFEndorsementRequestQuotePoliciesInner) GetMinimumEarnedPercent() float32`

GetMinimumEarnedPercent returns the MinimumEarnedPercent field if non-nil, zero value otherwise.

### GetMinimumEarnedPercentOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetMinimumEarnedPercentOk() (*float32, bool)`

GetMinimumEarnedPercentOk returns a tuple with the MinimumEarnedPercent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumEarnedPercent

`func (o *PFEndorsementRequestQuotePoliciesInner) SetMinimumEarnedPercent(v float32)`

SetMinimumEarnedPercent sets MinimumEarnedPercent field to given value.

### HasMinimumEarnedPercent

`func (o *PFEndorsementRequestQuotePoliciesInner) HasMinimumEarnedPercent() bool`

HasMinimumEarnedPercent returns a boolean if a field has been set.

### GetAuditable

`func (o *PFEndorsementRequestQuotePoliciesInner) GetAuditable() bool`

GetAuditable returns the Auditable field if non-nil, zero value otherwise.

### GetAuditableOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetAuditableOk() (*bool, bool)`

GetAuditableOk returns a tuple with the Auditable field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuditable

`func (o *PFEndorsementRequestQuotePoliciesInner) SetAuditable(v bool)`

SetAuditable sets Auditable field to given value.

### HasAuditable

`func (o *PFEndorsementRequestQuotePoliciesInner) HasAuditable() bool`

HasAuditable returns a boolean if a field has been set.

### GetCancelDays

`func (o *PFEndorsementRequestQuotePoliciesInner) GetCancelDays() string`

GetCancelDays returns the CancelDays field if non-nil, zero value otherwise.

### GetCancelDaysOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetCancelDaysOk() (*string, bool)`

GetCancelDaysOk returns a tuple with the CancelDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCancelDays

`func (o *PFEndorsementRequestQuotePoliciesInner) SetCancelDays(v string)`

SetCancelDays sets CancelDays field to given value.

### HasCancelDays

`func (o *PFEndorsementRequestQuotePoliciesInner) HasCancelDays() bool`

HasCancelDays returns a boolean if a field has been set.

### GetLossPayeeRequested

`func (o *PFEndorsementRequestQuotePoliciesInner) GetLossPayeeRequested() bool`

GetLossPayeeRequested returns the LossPayeeRequested field if non-nil, zero value otherwise.

### GetLossPayeeRequestedOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetLossPayeeRequestedOk() (*bool, bool)`

GetLossPayeeRequestedOk returns a tuple with the LossPayeeRequested field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLossPayeeRequested

`func (o *PFEndorsementRequestQuotePoliciesInner) SetLossPayeeRequested(v bool)`

SetLossPayeeRequested sets LossPayeeRequested field to given value.

### HasLossPayeeRequested

`func (o *PFEndorsementRequestQuotePoliciesInner) HasLossPayeeRequested() bool`

HasLossPayeeRequested returns a boolean if a field has been set.

### GetMinimumLiability

`func (o *PFEndorsementRequestQuotePoliciesInner) GetMinimumLiability() float32`

GetMinimumLiability returns the MinimumLiability field if non-nil, zero value otherwise.

### GetMinimumLiabilityOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetMinimumLiabilityOk() (*float32, bool)`

GetMinimumLiabilityOk returns a tuple with the MinimumLiability field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMinimumLiability

`func (o *PFEndorsementRequestQuotePoliciesInner) SetMinimumLiability(v float32)`

SetMinimumLiability sets MinimumLiability field to given value.

### HasMinimumLiability

`func (o *PFEndorsementRequestQuotePoliciesInner) HasMinimumLiability() bool`

HasMinimumLiability returns a boolean if a field has been set.

### GetMaximumLiability

`func (o *PFEndorsementRequestQuotePoliciesInner) GetMaximumLiability() float32`

GetMaximumLiability returns the MaximumLiability field if non-nil, zero value otherwise.

### GetMaximumLiabilityOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetMaximumLiabilityOk() (*float32, bool)`

GetMaximumLiabilityOk returns a tuple with the MaximumLiability field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaximumLiability

`func (o *PFEndorsementRequestQuotePoliciesInner) SetMaximumLiability(v float32)`

SetMaximumLiability sets MaximumLiability field to given value.

### HasMaximumLiability

`func (o *PFEndorsementRequestQuotePoliciesInner) HasMaximumLiability() bool`

HasMaximumLiability returns a boolean if a field has been set.

### GetTotalPayFunding

`func (o *PFEndorsementRequestQuotePoliciesInner) GetTotalPayFunding() []PFEndorsementRequestQuotePoliciesInnerTotalPayFundingInner`

GetTotalPayFunding returns the TotalPayFunding field if non-nil, zero value otherwise.

### GetTotalPayFundingOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetTotalPayFundingOk() (*[]PFEndorsementRequestQuotePoliciesInnerTotalPayFundingInner, bool)`

GetTotalPayFundingOk returns a tuple with the TotalPayFunding field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalPayFunding

`func (o *PFEndorsementRequestQuotePoliciesInner) SetTotalPayFunding(v []PFEndorsementRequestQuotePoliciesInnerTotalPayFundingInner)`

SetTotalPayFunding sets TotalPayFunding field to given value.

### HasTotalPayFunding

`func (o *PFEndorsementRequestQuotePoliciesInner) HasTotalPayFunding() bool`

HasTotalPayFunding returns a boolean if a field has been set.

### GetPolicyFee

`func (o *PFEndorsementRequestQuotePoliciesInner) GetPolicyFee() []PFEndorsementRequestQuotePoliciesInnerPolicyFeeInner`

GetPolicyFee returns the PolicyFee field if non-nil, zero value otherwise.

### GetPolicyFeeOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetPolicyFeeOk() (*[]PFEndorsementRequestQuotePoliciesInnerPolicyFeeInner, bool)`

GetPolicyFeeOk returns a tuple with the PolicyFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicyFee

`func (o *PFEndorsementRequestQuotePoliciesInner) SetPolicyFee(v []PFEndorsementRequestQuotePoliciesInnerPolicyFeeInner)`

SetPolicyFee sets PolicyFee field to given value.

### HasPolicyFee

`func (o *PFEndorsementRequestQuotePoliciesInner) HasPolicyFee() bool`

HasPolicyFee returns a boolean if a field has been set.

### GetInvoiceNumber

`func (o *PFEndorsementRequestQuotePoliciesInner) GetInvoiceNumber() string`

GetInvoiceNumber returns the InvoiceNumber field if non-nil, zero value otherwise.

### GetInvoiceNumberOk

`func (o *PFEndorsementRequestQuotePoliciesInner) GetInvoiceNumberOk() (*string, bool)`

GetInvoiceNumberOk returns a tuple with the InvoiceNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceNumber

`func (o *PFEndorsementRequestQuotePoliciesInner) SetInvoiceNumber(v string)`

SetInvoiceNumber sets InvoiceNumber field to given value.

### HasInvoiceNumber

`func (o *PFEndorsementRequestQuotePoliciesInner) HasInvoiceNumber() bool`

HasInvoiceNumber returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


