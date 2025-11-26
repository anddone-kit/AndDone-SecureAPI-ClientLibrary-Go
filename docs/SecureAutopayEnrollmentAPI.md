# \SecureAutopayEnrollmentAPI

All URIs are relative to *https://api.uat.anddone.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SecureAutopayenrollmentPost**](SecureAutopayEnrollmentAPI.md#SecureAutopayenrollmentPost) | **Post** /secure/autopayenrollment | This API is used for Autopay Enrollment.



## SecureAutopayenrollmentPost

> AutoPayEnrollmentResponse SecureAutopayenrollmentPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).AutoPayEnrollmentRequest(autoPayEnrollmentRequest).Execute()

This API is used for Autopay Enrollment.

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
	autoPayEnrollmentRequest := *openapiclient.NewAutoPayEnrollmentRequest("QuoteKey_example", "PaymentIntentId_example", "EmailAddress_example", "ProcessMethod_example") // AutoPayEnrollmentRequest | Autopay Enrollment Detail

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureAutopayEnrollmentAPI.SecureAutopayenrollmentPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).AutoPayEnrollmentRequest(autoPayEnrollmentRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureAutopayEnrollmentAPI.SecureAutopayenrollmentPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureAutopayenrollmentPost`: AutoPayEnrollmentResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureAutopayEnrollmentAPI.SecureAutopayenrollmentPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureAutopayenrollmentPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **autoPayEnrollmentRequest** | [**AutoPayEnrollmentRequest**](AutoPayEnrollmentRequest.md) | Autopay Enrollment Detail | 

### Return type

[**AutoPayEnrollmentResponse**](AutoPayEnrollmentResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

