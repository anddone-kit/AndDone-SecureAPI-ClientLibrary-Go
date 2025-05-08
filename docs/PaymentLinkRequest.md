# PaymentLinkRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MerchantId** | **string** |  | 
**Title** | **string** |  | 
**Amount** | **float32** |  | 
**PaymentDescription** | Pointer to **string** |  | [optional] 
**Customers** | Pointer to [**[]PaymentLinkResponseCustomersInner**](PaymentLinkResponseCustomersInner.md) |  | [optional] 
**InvoiceNumber** | Pointer to **string** |  | [optional] 
**ExpireBy** | Pointer to **float32** |  | [optional] 
**ExpireIn** | **int32** |  | 
**ExpireInUnit** | **string** |  | 
**ExpireOn** | Pointer to **string** |  | [optional] 
**LineItems** | Pointer to [**[]PaymentLinkResponseLineItemsInner**](PaymentLinkResponseLineItemsInner.md) |  | [optional] 
**ShortDescription** | Pointer to **string** |  | [optional] 
**ResponseType** | Pointer to **string** |  | [optional] 
**CallbackParameters** | Pointer to [**PaymentLinkResponseCallbackParameters**](PaymentLinkResponseCallbackParameters.md) |  | [optional] 
**Settings** | [**PaymentLinkRequestSettings**](PaymentLinkRequestSettings.md) |  | 
**PaymentLinkType** | Pointer to **string** |  | [optional] 
**SaveForFuture** | Pointer to **bool** |  | [optional] 
**Splits** | Pointer to [**[]PaymentIntentRequestSplitsInner**](PaymentIntentRequestSplitsInner.md) |  | [optional] 
**QuoteKey** | Pointer to **string** |  | [optional] 
**AccountNumber** | Pointer to **string** |  | [optional] 
**ReferenceType** | Pointer to **string** |  | [optional] 
**ReferenceNumber** | Pointer to **string** |  | [optional] 
**ReferenceKey** | Pointer to **string** |  | [optional] 
**ReferenceDataList** | [**[]PaymentLinkResponseReferenceDataListInner**](PaymentLinkResponseReferenceDataListInner.md) |  | 
**EnablePremiumFinance** | Pointer to **bool** |  | [optional] 
**SuppressTechnologyFee** | Pointer to **bool** |  | [optional] 
**OverrideTechnologyFee** | Pointer to **float32** |  | [optional] 
**PlatformSettlementStatus** | Pointer to **string** |  | [optional] 
**IsPayInFull** | Pointer to **bool** |  | [optional] 
**IsPremiumFinancier** | Pointer to **bool** |  | [optional] 
**Pfr** | Pointer to [**PaymentIntentRequestPfr**](PaymentIntentRequestPfr.md) |  | [optional] 
**PfType** | Pointer to **string** |  | [optional] 

## Methods

### NewPaymentLinkRequest

`func NewPaymentLinkRequest(merchantId string, title string, amount float32, expireIn int32, expireInUnit string, settings PaymentLinkRequestSettings, referenceDataList []PaymentLinkResponseReferenceDataListInner, ) *PaymentLinkRequest`

NewPaymentLinkRequest instantiates a new PaymentLinkRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentLinkRequestWithDefaults

`func NewPaymentLinkRequestWithDefaults() *PaymentLinkRequest`

NewPaymentLinkRequestWithDefaults instantiates a new PaymentLinkRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMerchantId

`func (o *PaymentLinkRequest) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *PaymentLinkRequest) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *PaymentLinkRequest) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.


### GetTitle

`func (o *PaymentLinkRequest) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *PaymentLinkRequest) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *PaymentLinkRequest) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetAmount

`func (o *PaymentLinkRequest) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *PaymentLinkRequest) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *PaymentLinkRequest) SetAmount(v float32)`

SetAmount sets Amount field to given value.


### GetPaymentDescription

`func (o *PaymentLinkRequest) GetPaymentDescription() string`

GetPaymentDescription returns the PaymentDescription field if non-nil, zero value otherwise.

### GetPaymentDescriptionOk

`func (o *PaymentLinkRequest) GetPaymentDescriptionOk() (*string, bool)`

GetPaymentDescriptionOk returns a tuple with the PaymentDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentDescription

`func (o *PaymentLinkRequest) SetPaymentDescription(v string)`

SetPaymentDescription sets PaymentDescription field to given value.

### HasPaymentDescription

`func (o *PaymentLinkRequest) HasPaymentDescription() bool`

HasPaymentDescription returns a boolean if a field has been set.

### GetCustomers

`func (o *PaymentLinkRequest) GetCustomers() []PaymentLinkResponseCustomersInner`

GetCustomers returns the Customers field if non-nil, zero value otherwise.

### GetCustomersOk

`func (o *PaymentLinkRequest) GetCustomersOk() (*[]PaymentLinkResponseCustomersInner, bool)`

GetCustomersOk returns a tuple with the Customers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomers

`func (o *PaymentLinkRequest) SetCustomers(v []PaymentLinkResponseCustomersInner)`

SetCustomers sets Customers field to given value.

### HasCustomers

`func (o *PaymentLinkRequest) HasCustomers() bool`

HasCustomers returns a boolean if a field has been set.

### GetInvoiceNumber

`func (o *PaymentLinkRequest) GetInvoiceNumber() string`

GetInvoiceNumber returns the InvoiceNumber field if non-nil, zero value otherwise.

### GetInvoiceNumberOk

`func (o *PaymentLinkRequest) GetInvoiceNumberOk() (*string, bool)`

GetInvoiceNumberOk returns a tuple with the InvoiceNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceNumber

`func (o *PaymentLinkRequest) SetInvoiceNumber(v string)`

SetInvoiceNumber sets InvoiceNumber field to given value.

### HasInvoiceNumber

`func (o *PaymentLinkRequest) HasInvoiceNumber() bool`

HasInvoiceNumber returns a boolean if a field has been set.

### GetExpireBy

`func (o *PaymentLinkRequest) GetExpireBy() float32`

GetExpireBy returns the ExpireBy field if non-nil, zero value otherwise.

### GetExpireByOk

`func (o *PaymentLinkRequest) GetExpireByOk() (*float32, bool)`

GetExpireByOk returns a tuple with the ExpireBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireBy

`func (o *PaymentLinkRequest) SetExpireBy(v float32)`

SetExpireBy sets ExpireBy field to given value.

### HasExpireBy

`func (o *PaymentLinkRequest) HasExpireBy() bool`

HasExpireBy returns a boolean if a field has been set.

### GetExpireIn

`func (o *PaymentLinkRequest) GetExpireIn() int32`

GetExpireIn returns the ExpireIn field if non-nil, zero value otherwise.

### GetExpireInOk

`func (o *PaymentLinkRequest) GetExpireInOk() (*int32, bool)`

GetExpireInOk returns a tuple with the ExpireIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireIn

`func (o *PaymentLinkRequest) SetExpireIn(v int32)`

SetExpireIn sets ExpireIn field to given value.


### GetExpireInUnit

`func (o *PaymentLinkRequest) GetExpireInUnit() string`

GetExpireInUnit returns the ExpireInUnit field if non-nil, zero value otherwise.

### GetExpireInUnitOk

`func (o *PaymentLinkRequest) GetExpireInUnitOk() (*string, bool)`

GetExpireInUnitOk returns a tuple with the ExpireInUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireInUnit

`func (o *PaymentLinkRequest) SetExpireInUnit(v string)`

SetExpireInUnit sets ExpireInUnit field to given value.


### GetExpireOn

`func (o *PaymentLinkRequest) GetExpireOn() string`

GetExpireOn returns the ExpireOn field if non-nil, zero value otherwise.

### GetExpireOnOk

`func (o *PaymentLinkRequest) GetExpireOnOk() (*string, bool)`

GetExpireOnOk returns a tuple with the ExpireOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireOn

`func (o *PaymentLinkRequest) SetExpireOn(v string)`

SetExpireOn sets ExpireOn field to given value.

### HasExpireOn

`func (o *PaymentLinkRequest) HasExpireOn() bool`

HasExpireOn returns a boolean if a field has been set.

### GetLineItems

`func (o *PaymentLinkRequest) GetLineItems() []PaymentLinkResponseLineItemsInner`

GetLineItems returns the LineItems field if non-nil, zero value otherwise.

### GetLineItemsOk

`func (o *PaymentLinkRequest) GetLineItemsOk() (*[]PaymentLinkResponseLineItemsInner, bool)`

GetLineItemsOk returns a tuple with the LineItems field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLineItems

`func (o *PaymentLinkRequest) SetLineItems(v []PaymentLinkResponseLineItemsInner)`

SetLineItems sets LineItems field to given value.

### HasLineItems

`func (o *PaymentLinkRequest) HasLineItems() bool`

HasLineItems returns a boolean if a field has been set.

### GetShortDescription

`func (o *PaymentLinkRequest) GetShortDescription() string`

GetShortDescription returns the ShortDescription field if non-nil, zero value otherwise.

### GetShortDescriptionOk

`func (o *PaymentLinkRequest) GetShortDescriptionOk() (*string, bool)`

GetShortDescriptionOk returns a tuple with the ShortDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShortDescription

`func (o *PaymentLinkRequest) SetShortDescription(v string)`

SetShortDescription sets ShortDescription field to given value.

### HasShortDescription

`func (o *PaymentLinkRequest) HasShortDescription() bool`

HasShortDescription returns a boolean if a field has been set.

### GetResponseType

`func (o *PaymentLinkRequest) GetResponseType() string`

GetResponseType returns the ResponseType field if non-nil, zero value otherwise.

### GetResponseTypeOk

`func (o *PaymentLinkRequest) GetResponseTypeOk() (*string, bool)`

GetResponseTypeOk returns a tuple with the ResponseType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseType

`func (o *PaymentLinkRequest) SetResponseType(v string)`

SetResponseType sets ResponseType field to given value.

### HasResponseType

`func (o *PaymentLinkRequest) HasResponseType() bool`

HasResponseType returns a boolean if a field has been set.

### GetCallbackParameters

`func (o *PaymentLinkRequest) GetCallbackParameters() PaymentLinkResponseCallbackParameters`

GetCallbackParameters returns the CallbackParameters field if non-nil, zero value otherwise.

### GetCallbackParametersOk

`func (o *PaymentLinkRequest) GetCallbackParametersOk() (*PaymentLinkResponseCallbackParameters, bool)`

GetCallbackParametersOk returns a tuple with the CallbackParameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallbackParameters

`func (o *PaymentLinkRequest) SetCallbackParameters(v PaymentLinkResponseCallbackParameters)`

SetCallbackParameters sets CallbackParameters field to given value.

### HasCallbackParameters

`func (o *PaymentLinkRequest) HasCallbackParameters() bool`

HasCallbackParameters returns a boolean if a field has been set.

### GetSettings

`func (o *PaymentLinkRequest) GetSettings() PaymentLinkRequestSettings`

GetSettings returns the Settings field if non-nil, zero value otherwise.

### GetSettingsOk

`func (o *PaymentLinkRequest) GetSettingsOk() (*PaymentLinkRequestSettings, bool)`

GetSettingsOk returns a tuple with the Settings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettings

`func (o *PaymentLinkRequest) SetSettings(v PaymentLinkRequestSettings)`

SetSettings sets Settings field to given value.


### GetPaymentLinkType

`func (o *PaymentLinkRequest) GetPaymentLinkType() string`

GetPaymentLinkType returns the PaymentLinkType field if non-nil, zero value otherwise.

### GetPaymentLinkTypeOk

`func (o *PaymentLinkRequest) GetPaymentLinkTypeOk() (*string, bool)`

GetPaymentLinkTypeOk returns a tuple with the PaymentLinkType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentLinkType

`func (o *PaymentLinkRequest) SetPaymentLinkType(v string)`

SetPaymentLinkType sets PaymentLinkType field to given value.

### HasPaymentLinkType

`func (o *PaymentLinkRequest) HasPaymentLinkType() bool`

HasPaymentLinkType returns a boolean if a field has been set.

### GetSaveForFuture

`func (o *PaymentLinkRequest) GetSaveForFuture() bool`

GetSaveForFuture returns the SaveForFuture field if non-nil, zero value otherwise.

### GetSaveForFutureOk

`func (o *PaymentLinkRequest) GetSaveForFutureOk() (*bool, bool)`

GetSaveForFutureOk returns a tuple with the SaveForFuture field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSaveForFuture

`func (o *PaymentLinkRequest) SetSaveForFuture(v bool)`

SetSaveForFuture sets SaveForFuture field to given value.

### HasSaveForFuture

`func (o *PaymentLinkRequest) HasSaveForFuture() bool`

HasSaveForFuture returns a boolean if a field has been set.

### GetSplits

`func (o *PaymentLinkRequest) GetSplits() []PaymentIntentRequestSplitsInner`

GetSplits returns the Splits field if non-nil, zero value otherwise.

### GetSplitsOk

`func (o *PaymentLinkRequest) GetSplitsOk() (*[]PaymentIntentRequestSplitsInner, bool)`

GetSplitsOk returns a tuple with the Splits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSplits

`func (o *PaymentLinkRequest) SetSplits(v []PaymentIntentRequestSplitsInner)`

SetSplits sets Splits field to given value.

### HasSplits

`func (o *PaymentLinkRequest) HasSplits() bool`

HasSplits returns a boolean if a field has been set.

### GetQuoteKey

`func (o *PaymentLinkRequest) GetQuoteKey() string`

GetQuoteKey returns the QuoteKey field if non-nil, zero value otherwise.

### GetQuoteKeyOk

`func (o *PaymentLinkRequest) GetQuoteKeyOk() (*string, bool)`

GetQuoteKeyOk returns a tuple with the QuoteKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuoteKey

`func (o *PaymentLinkRequest) SetQuoteKey(v string)`

SetQuoteKey sets QuoteKey field to given value.

### HasQuoteKey

`func (o *PaymentLinkRequest) HasQuoteKey() bool`

HasQuoteKey returns a boolean if a field has been set.

### GetAccountNumber

`func (o *PaymentLinkRequest) GetAccountNumber() string`

GetAccountNumber returns the AccountNumber field if non-nil, zero value otherwise.

### GetAccountNumberOk

`func (o *PaymentLinkRequest) GetAccountNumberOk() (*string, bool)`

GetAccountNumberOk returns a tuple with the AccountNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountNumber

`func (o *PaymentLinkRequest) SetAccountNumber(v string)`

SetAccountNumber sets AccountNumber field to given value.

### HasAccountNumber

`func (o *PaymentLinkRequest) HasAccountNumber() bool`

HasAccountNumber returns a boolean if a field has been set.

### GetReferenceType

`func (o *PaymentLinkRequest) GetReferenceType() string`

GetReferenceType returns the ReferenceType field if non-nil, zero value otherwise.

### GetReferenceTypeOk

`func (o *PaymentLinkRequest) GetReferenceTypeOk() (*string, bool)`

GetReferenceTypeOk returns a tuple with the ReferenceType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceType

`func (o *PaymentLinkRequest) SetReferenceType(v string)`

SetReferenceType sets ReferenceType field to given value.

### HasReferenceType

`func (o *PaymentLinkRequest) HasReferenceType() bool`

HasReferenceType returns a boolean if a field has been set.

### GetReferenceNumber

`func (o *PaymentLinkRequest) GetReferenceNumber() string`

GetReferenceNumber returns the ReferenceNumber field if non-nil, zero value otherwise.

### GetReferenceNumberOk

`func (o *PaymentLinkRequest) GetReferenceNumberOk() (*string, bool)`

GetReferenceNumberOk returns a tuple with the ReferenceNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceNumber

`func (o *PaymentLinkRequest) SetReferenceNumber(v string)`

SetReferenceNumber sets ReferenceNumber field to given value.

### HasReferenceNumber

`func (o *PaymentLinkRequest) HasReferenceNumber() bool`

HasReferenceNumber returns a boolean if a field has been set.

### GetReferenceKey

`func (o *PaymentLinkRequest) GetReferenceKey() string`

GetReferenceKey returns the ReferenceKey field if non-nil, zero value otherwise.

### GetReferenceKeyOk

`func (o *PaymentLinkRequest) GetReferenceKeyOk() (*string, bool)`

GetReferenceKeyOk returns a tuple with the ReferenceKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceKey

`func (o *PaymentLinkRequest) SetReferenceKey(v string)`

SetReferenceKey sets ReferenceKey field to given value.

### HasReferenceKey

`func (o *PaymentLinkRequest) HasReferenceKey() bool`

HasReferenceKey returns a boolean if a field has been set.

### GetReferenceDataList

`func (o *PaymentLinkRequest) GetReferenceDataList() []PaymentLinkResponseReferenceDataListInner`

GetReferenceDataList returns the ReferenceDataList field if non-nil, zero value otherwise.

### GetReferenceDataListOk

`func (o *PaymentLinkRequest) GetReferenceDataListOk() (*[]PaymentLinkResponseReferenceDataListInner, bool)`

GetReferenceDataListOk returns a tuple with the ReferenceDataList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceDataList

`func (o *PaymentLinkRequest) SetReferenceDataList(v []PaymentLinkResponseReferenceDataListInner)`

SetReferenceDataList sets ReferenceDataList field to given value.


### GetEnablePremiumFinance

`func (o *PaymentLinkRequest) GetEnablePremiumFinance() bool`

GetEnablePremiumFinance returns the EnablePremiumFinance field if non-nil, zero value otherwise.

### GetEnablePremiumFinanceOk

`func (o *PaymentLinkRequest) GetEnablePremiumFinanceOk() (*bool, bool)`

GetEnablePremiumFinanceOk returns a tuple with the EnablePremiumFinance field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEnablePremiumFinance

`func (o *PaymentLinkRequest) SetEnablePremiumFinance(v bool)`

SetEnablePremiumFinance sets EnablePremiumFinance field to given value.

### HasEnablePremiumFinance

`func (o *PaymentLinkRequest) HasEnablePremiumFinance() bool`

HasEnablePremiumFinance returns a boolean if a field has been set.

### GetSuppressTechnologyFee

`func (o *PaymentLinkRequest) GetSuppressTechnologyFee() bool`

GetSuppressTechnologyFee returns the SuppressTechnologyFee field if non-nil, zero value otherwise.

### GetSuppressTechnologyFeeOk

`func (o *PaymentLinkRequest) GetSuppressTechnologyFeeOk() (*bool, bool)`

GetSuppressTechnologyFeeOk returns a tuple with the SuppressTechnologyFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuppressTechnologyFee

`func (o *PaymentLinkRequest) SetSuppressTechnologyFee(v bool)`

SetSuppressTechnologyFee sets SuppressTechnologyFee field to given value.

### HasSuppressTechnologyFee

`func (o *PaymentLinkRequest) HasSuppressTechnologyFee() bool`

HasSuppressTechnologyFee returns a boolean if a field has been set.

### GetOverrideTechnologyFee

`func (o *PaymentLinkRequest) GetOverrideTechnologyFee() float32`

GetOverrideTechnologyFee returns the OverrideTechnologyFee field if non-nil, zero value otherwise.

### GetOverrideTechnologyFeeOk

`func (o *PaymentLinkRequest) GetOverrideTechnologyFeeOk() (*float32, bool)`

GetOverrideTechnologyFeeOk returns a tuple with the OverrideTechnologyFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrideTechnologyFee

`func (o *PaymentLinkRequest) SetOverrideTechnologyFee(v float32)`

SetOverrideTechnologyFee sets OverrideTechnologyFee field to given value.

### HasOverrideTechnologyFee

`func (o *PaymentLinkRequest) HasOverrideTechnologyFee() bool`

HasOverrideTechnologyFee returns a boolean if a field has been set.

### GetPlatformSettlementStatus

`func (o *PaymentLinkRequest) GetPlatformSettlementStatus() string`

GetPlatformSettlementStatus returns the PlatformSettlementStatus field if non-nil, zero value otherwise.

### GetPlatformSettlementStatusOk

`func (o *PaymentLinkRequest) GetPlatformSettlementStatusOk() (*string, bool)`

GetPlatformSettlementStatusOk returns a tuple with the PlatformSettlementStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPlatformSettlementStatus

`func (o *PaymentLinkRequest) SetPlatformSettlementStatus(v string)`

SetPlatformSettlementStatus sets PlatformSettlementStatus field to given value.

### HasPlatformSettlementStatus

`func (o *PaymentLinkRequest) HasPlatformSettlementStatus() bool`

HasPlatformSettlementStatus returns a boolean if a field has been set.

### GetIsPayInFull

`func (o *PaymentLinkRequest) GetIsPayInFull() bool`

GetIsPayInFull returns the IsPayInFull field if non-nil, zero value otherwise.

### GetIsPayInFullOk

`func (o *PaymentLinkRequest) GetIsPayInFullOk() (*bool, bool)`

GetIsPayInFullOk returns a tuple with the IsPayInFull field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPayInFull

`func (o *PaymentLinkRequest) SetIsPayInFull(v bool)`

SetIsPayInFull sets IsPayInFull field to given value.

### HasIsPayInFull

`func (o *PaymentLinkRequest) HasIsPayInFull() bool`

HasIsPayInFull returns a boolean if a field has been set.

### GetIsPremiumFinancier

`func (o *PaymentLinkRequest) GetIsPremiumFinancier() bool`

GetIsPremiumFinancier returns the IsPremiumFinancier field if non-nil, zero value otherwise.

### GetIsPremiumFinancierOk

`func (o *PaymentLinkRequest) GetIsPremiumFinancierOk() (*bool, bool)`

GetIsPremiumFinancierOk returns a tuple with the IsPremiumFinancier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPremiumFinancier

`func (o *PaymentLinkRequest) SetIsPremiumFinancier(v bool)`

SetIsPremiumFinancier sets IsPremiumFinancier field to given value.

### HasIsPremiumFinancier

`func (o *PaymentLinkRequest) HasIsPremiumFinancier() bool`

HasIsPremiumFinancier returns a boolean if a field has been set.

### GetPfr

`func (o *PaymentLinkRequest) GetPfr() PaymentIntentRequestPfr`

GetPfr returns the Pfr field if non-nil, zero value otherwise.

### GetPfrOk

`func (o *PaymentLinkRequest) GetPfrOk() (*PaymentIntentRequestPfr, bool)`

GetPfrOk returns a tuple with the Pfr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPfr

`func (o *PaymentLinkRequest) SetPfr(v PaymentIntentRequestPfr)`

SetPfr sets Pfr field to given value.

### HasPfr

`func (o *PaymentLinkRequest) HasPfr() bool`

HasPfr returns a boolean if a field has been set.

### GetPfType

`func (o *PaymentLinkRequest) GetPfType() string`

GetPfType returns the PfType field if non-nil, zero value otherwise.

### GetPfTypeOk

`func (o *PaymentLinkRequest) GetPfTypeOk() (*string, bool)`

GetPfTypeOk returns a tuple with the PfType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPfType

`func (o *PaymentLinkRequest) SetPfType(v string)`

SetPfType sets PfType field to given value.

### HasPfType

`func (o *PaymentLinkRequest) HasPfType() bool`

HasPfType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


