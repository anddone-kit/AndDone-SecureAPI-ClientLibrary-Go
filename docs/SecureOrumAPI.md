# \SecureOrumAPI

All URIs are relative to *https://api.uat.anddone.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SecureBankaccountsDetailsPost**](SecureOrumAPI.md#SecureBankaccountsDetailsPost) | **Post** /secure/bankaccounts/details | This API will request for verified bank account.
[**SecureBankaccountsVerifyPost**](SecureOrumAPI.md#SecureBankaccountsVerifyPost) | **Post** /secure/bankaccounts/verify | This API will request for account verification.



## SecureBankaccountsDetailsPost

> []VerifyBankAccountResponse SecureBankaccountsDetailsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).Id(id).Type_(type_).VerificationEntityRequest(verificationEntityRequest).Execute()

This API will request for verified bank account.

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
	id := "id_example" // string | The Bank Account Entity Id (optional)
	type_ := "type__example" // string | Set Type (optional)
	verificationEntityRequest := *openapiclient.NewVerificationEntityRequest("Id_example") // VerificationEntityRequest | Verification Entity (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureOrumAPI.SecureBankaccountsDetailsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).Id(id).Type_(type_).VerificationEntityRequest(verificationEntityRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureOrumAPI.SecureBankaccountsDetailsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureBankaccountsDetailsPost`: []VerifyBankAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureOrumAPI.SecureBankaccountsDetailsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureBankaccountsDetailsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **id** | **string** | The Bank Account Entity Id | 
 **type_** | **string** | Set Type | 
 **verificationEntityRequest** | [**VerificationEntityRequest**](VerificationEntityRequest.md) | Verification Entity | 

### Return type

[**[]VerifyBankAccountResponse**](VerifyBankAccountResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureBankaccountsVerifyPost

> []VerifyBankAccountResponse SecureBankaccountsVerifyPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).VerifyBankAccountRequest(verifyBankAccountRequest).Execute()

This API will request for account verification.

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
	verifyBankAccountRequest := *openapiclient.NewVerifyBankAccountRequest("AccountNumber_example", "RoutingNumber_example", "AccountHolderName_example") // VerifyBankAccountRequest | Bank Accout detals (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureOrumAPI.SecureBankaccountsVerifyPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).VerifyBankAccountRequest(verifyBankAccountRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureOrumAPI.SecureBankaccountsVerifyPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureBankaccountsVerifyPost`: []VerifyBankAccountResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureOrumAPI.SecureBankaccountsVerifyPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureBankaccountsVerifyPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **verifyBankAccountRequest** | [**VerifyBankAccountRequest**](VerifyBankAccountRequest.md) | Bank Accout detals | 

### Return type

[**[]VerifyBankAccountResponse**](VerifyBankAccountResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)

