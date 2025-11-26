# QuoteRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MerchantId** | Pointer to **string** |  | [optional] 
**OfferAutoPay** | Pointer to **bool** |  | [optional] 
**PaymentIntentId** | **string** |  | 
**Details** | [**QuoteRequestDetails**](QuoteRequestDetails.md) |  | 
**Insured** | [**QuoteRequestInsured**](QuoteRequestInsured.md) |  | 
**Agent** | [**QuoteRequestAgent**](QuoteRequestAgent.md) |  | 
**Policies** | [**[]QuoteRequestPoliciesInner**](QuoteRequestPoliciesInner.md) |  | 

## Methods

### NewQuoteRequest

`func NewQuoteRequest(paymentIntentId string, details QuoteRequestDetails, insured QuoteRequestInsured, agent QuoteRequestAgent, policies []QuoteRequestPoliciesInner, ) *QuoteRequest`

NewQuoteRequest instantiates a new QuoteRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQuoteRequestWithDefaults

`func NewQuoteRequestWithDefaults() *QuoteRequest`

NewQuoteRequestWithDefaults instantiates a new QuoteRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMerchantId

`func (o *QuoteRequest) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *QuoteRequest) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *QuoteRequest) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.

### HasMerchantId

`func (o *QuoteRequest) HasMerchantId() bool`

HasMerchantId returns a boolean if a field has been set.

### GetOfferAutoPay

`func (o *QuoteRequest) GetOfferAutoPay() bool`

GetOfferAutoPay returns the OfferAutoPay field if non-nil, zero value otherwise.

### GetOfferAutoPayOk

`func (o *QuoteRequest) GetOfferAutoPayOk() (*bool, bool)`

GetOfferAutoPayOk returns a tuple with the OfferAutoPay field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOfferAutoPay

`func (o *QuoteRequest) SetOfferAutoPay(v bool)`

SetOfferAutoPay sets OfferAutoPay field to given value.

### HasOfferAutoPay

`func (o *QuoteRequest) HasOfferAutoPay() bool`

HasOfferAutoPay returns a boolean if a field has been set.

### GetPaymentIntentId

`func (o *QuoteRequest) GetPaymentIntentId() string`

GetPaymentIntentId returns the PaymentIntentId field if non-nil, zero value otherwise.

### GetPaymentIntentIdOk

`func (o *QuoteRequest) GetPaymentIntentIdOk() (*string, bool)`

GetPaymentIntentIdOk returns a tuple with the PaymentIntentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentIntentId

`func (o *QuoteRequest) SetPaymentIntentId(v string)`

SetPaymentIntentId sets PaymentIntentId field to given value.


### GetDetails

`func (o *QuoteRequest) GetDetails() QuoteRequestDetails`

GetDetails returns the Details field if non-nil, zero value otherwise.

### GetDetailsOk

`func (o *QuoteRequest) GetDetailsOk() (*QuoteRequestDetails, bool)`

GetDetailsOk returns a tuple with the Details field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetails

`func (o *QuoteRequest) SetDetails(v QuoteRequestDetails)`

SetDetails sets Details field to given value.


### GetInsured

`func (o *QuoteRequest) GetInsured() QuoteRequestInsured`

GetInsured returns the Insured field if non-nil, zero value otherwise.

### GetInsuredOk

`func (o *QuoteRequest) GetInsuredOk() (*QuoteRequestInsured, bool)`

GetInsuredOk returns a tuple with the Insured field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInsured

`func (o *QuoteRequest) SetInsured(v QuoteRequestInsured)`

SetInsured sets Insured field to given value.


### GetAgent

`func (o *QuoteRequest) GetAgent() QuoteRequestAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *QuoteRequest) GetAgentOk() (*QuoteRequestAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *QuoteRequest) SetAgent(v QuoteRequestAgent)`

SetAgent sets Agent field to given value.


### GetPolicies

`func (o *QuoteRequest) GetPolicies() []QuoteRequestPoliciesInner`

GetPolicies returns the Policies field if non-nil, zero value otherwise.

### GetPoliciesOk

`func (o *QuoteRequest) GetPoliciesOk() (*[]QuoteRequestPoliciesInner, bool)`

GetPoliciesOk returns a tuple with the Policies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicies

`func (o *QuoteRequest) SetPolicies(v []QuoteRequestPoliciesInner)`

SetPolicies sets Policies field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


