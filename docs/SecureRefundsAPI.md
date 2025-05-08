# \SecureRefundsAPI

All URIs are relative to *https://api.uat.anddone.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SecureRefundsEligibilityPost**](SecureRefundsAPI.md#SecureRefundsEligibilityPost) | **Post** /secure/refunds/eligibility | This API return refund eligibility of a transaction.
[**SecureRefundsPost**](SecureRefundsAPI.md#SecureRefundsPost) | **Post** /secure/refunds | This API will refund a transaction which has been settled by the processor.



## SecureRefundsEligibilityPost

> RefundEligibility SecureRefundsEligibilityPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).TransactionRefundEligibilityRequest(transactionRefundEligibilityRequest).Execute()

This API return refund eligibility of a transaction.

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
	transactionRefundEligibilityRequest := *openapiclient.NewTransactionRefundEligibilityRequest("TransactionId_example") // TransactionRefundEligibilityRequest | refund Detail

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureRefundsAPI.SecureRefundsEligibilityPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).TransactionRefundEligibilityRequest(transactionRefundEligibilityRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureRefundsAPI.SecureRefundsEligibilityPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureRefundsEligibilityPost`: RefundEligibility
	fmt.Fprintf(os.Stdout, "Response from `SecureRefundsAPI.SecureRefundsEligibilityPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureRefundsEligibilityPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **transactionRefundEligibilityRequest** | [**TransactionRefundEligibilityRequest**](TransactionRefundEligibilityRequest.md) | refund Detail | 

### Return type

[**RefundEligibility**](RefundEligibility.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureRefundsPost

> SecureTransactionDetailDTO SecureRefundsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureTransactionRefundRequest(secureTransactionRefundRequest).Execute()

This API will refund a transaction which has been settled by the processor.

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
	secureTransactionRefundRequest := *openapiclient.NewSecureTransactionRefundRequest(float32(123), "TransactionId_example", "RefundReason_example", "RefundDetail_example", "RefundType_example") // SecureTransactionRefundRequest | Refund Detail

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureRefundsAPI.SecureRefundsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureTransactionRefundRequest(secureTransactionRefundRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureRefundsAPI.SecureRefundsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureRefundsPost`: SecureTransactionDetailDTO
	fmt.Fprintf(os.Stdout, "Response from `SecureRefundsAPI.SecureRefundsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureRefundsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **secureTransactionRefundRequest** | [**SecureTransactionRefundRequest**](SecureTransactionRefundRequest.md) | Refund Detail | 

### Return type

[**SecureTransactionDetailDTO**](SecureTransactionDetailDTO.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

