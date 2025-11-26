# \SecureOutboundPaymentsAPI

All URIs are relative to *https://api.uat.anddone.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**VendorapiSecureOutboundPaymentsTimelinesPost**](SecureOutboundPaymentsAPI.md#VendorapiSecureOutboundPaymentsTimelinesPost) | **Post** /vendorapi/secure/outboundPayments/timelines | This API gets outbound payment timelines
[**VendorapiSecureOutboundpaymentsCancelPost**](SecureOutboundPaymentsAPI.md#VendorapiSecureOutboundpaymentsCancelPost) | **Post** /vendorapi/secure/outboundpayments/cancel | This API cancel outbound payment request
[**VendorapiSecureOutboundpaymentsDetailPost**](SecureOutboundPaymentsAPI.md#VendorapiSecureOutboundpaymentsDetailPost) | **Post** /vendorapi/secure/outboundpayments/detail | This API fetch outbound payment by paymentId
[**VendorapiSecureOutboundpaymentsImagePost**](SecureOutboundPaymentsAPI.md#VendorapiSecureOutboundpaymentsImagePost) | **Post** /vendorapi/secure/outboundpayments/image | This API gets outbound payment JPG image in Base64 string format
[**VendorapiSecureOutboundpaymentsPost**](SecureOutboundPaymentsAPI.md#VendorapiSecureOutboundpaymentsPost) | **Post** /vendorapi/secure/outboundpayments | This API creates outbound payment request
[**VendorapiSecureOutboundpaymentsSearchPost**](SecureOutboundPaymentsAPI.md#VendorapiSecureOutboundpaymentsSearchPost) | **Post** /vendorapi/secure/outboundpayments/search | This API gets all outbound payment



## VendorapiSecureOutboundPaymentsTimelinesPost

> []OutboundPaymentTimelineResponseDTOInner VendorapiSecureOutboundPaymentsTimelinesPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentTimeLineRequestDto(paymentTimeLineRequestDto).Execute()

This API gets outbound payment timelines

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xApiKey := "xApiKey_example" // string | an authorization header
	xAppKey := "xAppKey_example" // string | an authorization header
	xVersion := float32(8.14) // float32 | x-version
	origin := "origin_example" // string | origin
	paymentTimeLineRequestDto := *openapiclient.NewPaymentTimeLineRequestDto("PaymentId_example") // PaymentTimeLineRequestDto | PaymentTimeLineRequestDto

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureOutboundPaymentsAPI.VendorapiSecureOutboundPaymentsTimelinesPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentTimeLineRequestDto(paymentTimeLineRequestDto).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureOutboundPaymentsAPI.VendorapiSecureOutboundPaymentsTimelinesPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VendorapiSecureOutboundPaymentsTimelinesPost`: []OutboundPaymentTimelineResponseDTOInner
	fmt.Fprintf(os.Stdout, "Response from `SecureOutboundPaymentsAPI.VendorapiSecureOutboundPaymentsTimelinesPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVendorapiSecureOutboundPaymentsTimelinesPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **paymentTimeLineRequestDto** | [**PaymentTimeLineRequestDto**](PaymentTimeLineRequestDto.md) | PaymentTimeLineRequestDto | 

### Return type

[**[]OutboundPaymentTimelineResponseDTOInner**](OutboundPaymentTimelineResponseDTOInner.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VendorapiSecureOutboundpaymentsCancelPost

> VendorapiSecureOutboundpaymentsCancelPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).CancelPaymentRequestDTO(cancelPaymentRequestDTO).Execute()

This API cancel outbound payment request

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xApiKey := "xApiKey_example" // string | an authorization header
	xAppKey := "xAppKey_example" // string | an authorization header
	xVersion := float32(8.14) // float32 | x-version
	origin := "origin_example" // string | origin
	cancelPaymentRequestDTO := *openapiclient.NewCancelPaymentRequestDTO("PaymentId_example") // CancelPaymentRequestDTO | CancelPaymentRequestDTO

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecureOutboundPaymentsAPI.VendorapiSecureOutboundpaymentsCancelPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).CancelPaymentRequestDTO(cancelPaymentRequestDTO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureOutboundPaymentsAPI.VendorapiSecureOutboundpaymentsCancelPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVendorapiSecureOutboundpaymentsCancelPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **cancelPaymentRequestDTO** | [**CancelPaymentRequestDTO**](CancelPaymentRequestDTO.md) | CancelPaymentRequestDTO | 

### Return type

 (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VendorapiSecureOutboundpaymentsDetailPost

> PaymentDetailResponseDTO VendorapiSecureOutboundpaymentsDetailPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentRequestDetailDTO(paymentRequestDetailDTO).Execute()

This API fetch outbound payment by paymentId

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xApiKey := "xApiKey_example" // string | an authorization header
	xAppKey := "xAppKey_example" // string | an authorization header
	xVersion := float32(8.14) // float32 | x-version
	origin := "origin_example" // string | origin
	paymentRequestDetailDTO := *openapiclient.NewPaymentRequestDetailDTO("PaymentId_example") // PaymentRequestDetailDTO | PaymentRequestDetailDTO

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureOutboundPaymentsAPI.VendorapiSecureOutboundpaymentsDetailPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentRequestDetailDTO(paymentRequestDetailDTO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureOutboundPaymentsAPI.VendorapiSecureOutboundpaymentsDetailPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VendorapiSecureOutboundpaymentsDetailPost`: PaymentDetailResponseDTO
	fmt.Fprintf(os.Stdout, "Response from `SecureOutboundPaymentsAPI.VendorapiSecureOutboundpaymentsDetailPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVendorapiSecureOutboundpaymentsDetailPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **paymentRequestDetailDTO** | [**PaymentRequestDetailDTO**](PaymentRequestDetailDTO.md) | PaymentRequestDetailDTO | 

### Return type

[**PaymentDetailResponseDTO**](PaymentDetailResponseDTO.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VendorapiSecureOutboundpaymentsImagePost

> OutboundPaymentImageResponseDTO VendorapiSecureOutboundpaymentsImagePost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentTimeLineRequestDto(paymentTimeLineRequestDto).Execute()

This API gets outbound payment JPG image in Base64 string format

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xApiKey := "xApiKey_example" // string | an authorization header
	xAppKey := "xAppKey_example" // string | an authorization header
	xVersion := float32(8.14) // float32 | x-version
	origin := "origin_example" // string | origin
	paymentTimeLineRequestDto := *openapiclient.NewPaymentTimeLineRequestDto("PaymentId_example") // PaymentTimeLineRequestDto | OutboundPaymentImageRequestDto

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureOutboundPaymentsAPI.VendorapiSecureOutboundpaymentsImagePost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentTimeLineRequestDto(paymentTimeLineRequestDto).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureOutboundPaymentsAPI.VendorapiSecureOutboundpaymentsImagePost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VendorapiSecureOutboundpaymentsImagePost`: OutboundPaymentImageResponseDTO
	fmt.Fprintf(os.Stdout, "Response from `SecureOutboundPaymentsAPI.VendorapiSecureOutboundpaymentsImagePost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVendorapiSecureOutboundpaymentsImagePostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **paymentTimeLineRequestDto** | [**PaymentTimeLineRequestDto**](PaymentTimeLineRequestDto.md) | OutboundPaymentImageRequestDto | 

### Return type

[**OutboundPaymentImageResponseDTO**](OutboundPaymentImageResponseDTO.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VendorapiSecureOutboundpaymentsPost

> PaymentResponseDto VendorapiSecureOutboundpaymentsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentRequestDto(paymentRequestDto).Execute()

This API creates outbound payment request

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xApiKey := "xApiKey_example" // string | an authorization header
	xAppKey := "xAppKey_example" // string | an authorization header
	xVersion := float32(8.14) // float32 | x-version
	origin := "origin_example" // string | origin
	paymentRequestDto := *openapiclient.NewPaymentRequestDto("VendorId_example", "PaymentMethod_example", float32(123), *openapiclient.NewPaymentRequestDtoData()) // PaymentRequestDto | PaymentRequestDto

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureOutboundPaymentsAPI.VendorapiSecureOutboundpaymentsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentRequestDto(paymentRequestDto).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureOutboundPaymentsAPI.VendorapiSecureOutboundpaymentsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VendorapiSecureOutboundpaymentsPost`: PaymentResponseDto
	fmt.Fprintf(os.Stdout, "Response from `SecureOutboundPaymentsAPI.VendorapiSecureOutboundpaymentsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVendorapiSecureOutboundpaymentsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **paymentRequestDto** | [**PaymentRequestDto**](PaymentRequestDto.md) | PaymentRequestDto | 

### Return type

[**PaymentResponseDto**](PaymentResponseDto.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VendorapiSecureOutboundpaymentsSearchPost

> PagePaymentListResponseDTO VendorapiSecureOutboundpaymentsSearchPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).VendorId(vendorId).PaymentBasedId(paymentBasedId).PaymentId(paymentId).VendorName(vendorName).PaymentMethodType(paymentMethodType).PaymentMethodStatus(paymentMethodStatus).Amount(amount).FromAmount(fromAmount).ToAmount(toAmount).StartDate(startDate).EndDate(endDate).SearchText(searchText).StartRow(startRow).PageSize(pageSize).SortField(sortField).Asc(asc).Execute()

This API gets all outbound payment

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xApiKey := "xApiKey_example" // string | an authorization header
	xAppKey := "xAppKey_example" // string | an authorization header
	xVersion := float32(8.14) // float32 | x-version
	origin := "origin_example" // string | origin
	vendorId := "vendorId_example" // string | sets vendorId (optional)
	paymentBasedId := "paymentBasedId_example" // string | sets paymentBasedId (optional)
	paymentId := "paymentId_example" // string | sets paymentId (optional)
	vendorName := "vendorName_example" // string | sets vendorName (optional)
	paymentMethodType := "paymentMethodType_example" // string | sets paymentMethodType (optional)
	paymentMethodStatus := "paymentMethodStatus_example" // string | sets paymentMethodStatus (optional)
	amount := float32(8.14) // float32 | sets amount (optional)
	fromAmount := float32(8.14) // float32 | sets fromAmount (optional)
	toAmount := float32(8.14) // float32 | sets toAmount (optional)
	startDate := "startDate_example" // string | sets startDate (optional)
	endDate := "endDate_example" // string | sets endDate (optional)
	searchText := "searchText_example" // string | sets searchText (optional)
	startRow := int32(56) // int32 | sets startRow (optional)
	pageSize := int32(56) // int32 | sets pageSize (optional)
	sortField := "sortField_example" // string | sets sortField (optional)
	asc := true // bool | Set Asc (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureOutboundPaymentsAPI.VendorapiSecureOutboundpaymentsSearchPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).VendorId(vendorId).PaymentBasedId(paymentBasedId).PaymentId(paymentId).VendorName(vendorName).PaymentMethodType(paymentMethodType).PaymentMethodStatus(paymentMethodStatus).Amount(amount).FromAmount(fromAmount).ToAmount(toAmount).StartDate(startDate).EndDate(endDate).SearchText(searchText).StartRow(startRow).PageSize(pageSize).SortField(sortField).Asc(asc).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureOutboundPaymentsAPI.VendorapiSecureOutboundpaymentsSearchPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VendorapiSecureOutboundpaymentsSearchPost`: PagePaymentListResponseDTO
	fmt.Fprintf(os.Stdout, "Response from `SecureOutboundPaymentsAPI.VendorapiSecureOutboundpaymentsSearchPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVendorapiSecureOutboundpaymentsSearchPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **vendorId** | **string** | sets vendorId | 
 **paymentBasedId** | **string** | sets paymentBasedId | 
 **paymentId** | **string** | sets paymentId | 
 **vendorName** | **string** | sets vendorName | 
 **paymentMethodType** | **string** | sets paymentMethodType | 
 **paymentMethodStatus** | **string** | sets paymentMethodStatus | 
 **amount** | **float32** | sets amount | 
 **fromAmount** | **float32** | sets fromAmount | 
 **toAmount** | **float32** | sets toAmount | 
 **startDate** | **string** | sets startDate | 
 **endDate** | **string** | sets endDate | 
 **searchText** | **string** | sets searchText | 
 **startRow** | **int32** | sets startRow | 
 **pageSize** | **int32** | sets pageSize | 
 **sortField** | **string** | sets sortField | 
 **asc** | **bool** | Set Asc | 

### Return type

[**PagePaymentListResponseDTO**](PagePaymentListResponseDTO.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

