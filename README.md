# AndDone Client Library - Go

This client library integrates with AndDone's secure APIs.

Please see our developer documentation & API Explorer, linked below, for detailed instructions on how to integrate this into your systems.

**Secure API Go Client**

This Go SDK is an auto-generated client for the AndDone Secure API, built using the [OpenAPI Generator](https://openapi-generator.tech).

* **API version**: 2.3
* **Package version**: 1.0.0
* **Generator version**: 7.9.0
* **Build package**: `org.openapitools.codegen.languages.GoClientCodegen`
* **Developer Documentation**: [DevDocs](https://docs.anddone.com/)
* **API Explorer**: [AndDone API Explorer](https://docs.anddone.com/explorer/)

---

## Table of Contents

* [Requirements](#requirements)
* [Installation](#installation)
* [Configuration](#configuration)
* [Quickstart](#quickstart)
* [API Endpoints](#api-endpoints)
* [Models](#models)
* [Authorization](#authorization)
* [Support & Versioning](#support--versioning)

---

## Requirements

* **Go 1.19+**
* Access to **AndDone Merchant Portal** for API keys.

---

## Installation

Install dependencies via `go get`:

```sh
go get github.com/stretchr/testify/assert
go get golang.org/x/net/context
```

Then import the package:

```go
import openapi "github.com/GIT_USER_ID/GIT_REPO_ID"
```

To use a proxy, set the `HTTP_PROXY` environment variable:

```go
os.Setenv("HTTP_PROXY", "http://proxy_name:proxy_port")
```

---

## Configuration

1. **Retrieve Developer Credentials:**

   1. Log in to AndDone Merchant Portal:

      * **UAT**: [https://portal.uat.anddone.com](https://portal.uat.anddone.com)
      * **Production**: [https://portal.anddone.com](https://portal.anddone.com)
   2. Go to **Developer → API Keys** in the left menu.
   3. Copy:

      * `xApiKey` (API Key)
      * `xAppKey` (App Key)

2. **Determine Your Origin:**
   The `origin` is your public IP address.
   Find it by searching **"what's my IP"** in Google or visiting [https://www.whatsmyip.org](https://www.whatsmyip.org).

   * Contact AndDone support to ensure your origin IP is registered.
   * Email: [integrations@anddone.com](mailto:integrations@anddone.com)

3. **Optional: Create a Configuration File:**
   Rename `config.example.json` to `config.json` and fill it with your values:

   ```json
   {
     "xApiKey": "YOUR_API_KEY",
     "xAppKey": "YOUR_APP_KEY",
     "xVersion": "2.3",
     "origin": "YOUR_IP_ADDRESS"
   }
   ```

---

## Quickstart

Here’s a minimal working example to call the **Secure Create Payment Intent API**:

```go
package main

import (
    "context"
    "fmt"
    openapi "github.com/anddone-kit/AndDone-SecureAPI-ClientLibrary-Go"
)

func main() {
    cfg := openapi.NewConfiguration()
    cfg.Servers = openapi.ServerConfigurations{
        {URL: "https://api.uat.anddone.com"},
    }
    client := openapi.NewAPIClient(cfg)

    auth := context.WithValue(context.Background(), openapi.ContextAPIKeys, map[string]openapi.APIKey{
        "x-api-key": {Key: "YOUR_API_KEY"},
        "x-app-key": {Key: "YOUR_APP_KEY"},
        "x-version": {Key: "2.3"},
        "origin":    {Key: "YOUR_ORIGIN"},
    })

    req := openapi.PaymentIntentRequest{
        SaveForFuture: openapi.PtrBool(true),
        Amount:        openapi.PtrInt64(10000),
        Title:         openapi.PtrString("YOUR UNIQUE TITLE"),
        ShortDescription: openapi.PtrString("shortDescription"),
        PaymentDescription: openapi.PtrString("paymentDescription"),
        InvoiceNumber: openapi.PtrString("go-sdk"),
        ExpiresIn:     openapi.PtrString("300000"),
        Intent: &openapi.PaymentIntentRequestIntent{
            PaymentTypes: &[]string{"CreditCard", "ACH"},
        },
        EnablePremiumFinance:        openapi.PtrBool(true),
        AdditionalDetailsPreference: openapi.PtrString("NoAdditionalDetails"),
    }

    resp, _, err := client.SecurePaymentIntentAPI.SecurePaymentintentsPost(auth).PaymentIntentRequest(req).Execute()
    if err != nil {
        fmt.Printf("Error calling SecurePaymentIntentApi: %v\n", err)
        return
    }
    fmt.Printf("Response: %+v\n", resp)
}
```

---

## API Endpoints

All URIs are relative to:

* **UAT**: `https://api.uat.anddone.com`
* **Production**: `https://api.anddone.com`

<details>
  <summary>Click to view all endpoints</summary>

Class | Method | HTTP request | Description
------------ | ------------- | ------------- | -------------
*SecureEmbeddedPremiumFinanceAPI* | [**SecureEpfMerchantsQuotesPolicyPut**](docs/SecureEmbeddedPremiumFinanceAPI.md#secureepfmerchantsquotespolicyput) | **Put** /secure/epf/merchants/quotes/policy | This API is will update the policy number
*SecureEmbeddedPremiumFinanceAPI* | [**SecureEpfQuotesBookingPut**](docs/SecureEmbeddedPremiumFinanceAPI.md#secureepfquotesbookingput) | **Put** /secure/epf/quotes/booking | This API will update PFA to book a quote.
*SecureEmbeddedPremiumFinanceAPI* | [**SecureEpfQuotesCaptureesignPut**](docs/SecureEmbeddedPremiumFinanceAPI.md#secureepfquotescaptureesignput) | **Put** /secure/epf/quotes/captureesign | This API will eSign the pfa with insured name.
*SecureEmbeddedPremiumFinanceAPI* | [**SecureEpfQuotesGeneratePost**](docs/SecureEmbeddedPremiumFinanceAPI.md#secureepfquotesgeneratepost) | **Post** /secure/epf/quotes/generate | This API is used to Generate Quotes
*SecureEmbeddedPremiumFinanceAPI* | [**SecureEpfQuotesIntentPost**](docs/SecureEmbeddedPremiumFinanceAPI.md#secureepfquotesintentpost) | **Post** /secure/epf/quotes/intent | This API will return quotes created againsts a payment intent.
*SecureEmbeddedPremiumFinanceAPI* | [**SecureEpfQuotesPost**](docs/SecureEmbeddedPremiumFinanceAPI.md#secureepfquotespost) | **Post** /secure/epf/quotes | This API will return quote by QuoteKey.
*SecureEmbeddedPremiumFinanceAPI* | [**SecureEpfRetrievepfaPost**](docs/SecureEmbeddedPremiumFinanceAPI.md#secureepfretrievepfapost) | **Post** /secure/epf/retrievepfa | This API will return PFA for given quoteKey.
*SecureEmbeddedPremiumFinanceEndorsementsAPI* | [**SecureEpfEndorsementsPost**](docs/SecureEmbeddedPremiumFinanceEndorsementsAPI.md#secureepfendorsementspost) | **Post** /secure/epf/endorsements | This API will do a check of eligibility of account
*SecureEmbeddedPremiumFinanceEndorsementsAPI* | [**SecureEpfQuoteEndorsementBookingPut**](docs/SecureEmbeddedPremiumFinanceEndorsementsAPI.md#secureepfquoteendorsementbookingput) | **Put** /secure/epf/quote/endorsement/booking | This API will update PFA to book a endorsement quote.
*SecureEmbeddedPremiumFinanceEndorsementsAPI* | [**SecureEpfQuoteEndorsementPost**](docs/SecureEmbeddedPremiumFinanceEndorsementsAPI.md#secureepfquoteendorsementpost) | **Post** /secure/epf/quote/endorsement | This API will do return a quote for an existing policy or new policy for an existing account
*SecureOrumAPI* | [**SecureBankaccountsDetailsPost**](docs/SecureOrumAPI.md#securebankaccountsdetailspost) | **Post** /secure/bankaccounts/details | This API will request for verified bank account.
*SecureOrumAPI* | [**SecureBankaccountsVerifyPost**](docs/SecureOrumAPI.md#securebankaccountsverifypost) | **Post** /secure/bankaccounts/verify | This API will request for account verification.
*SecureOutboundPaymentsAPI* | [**VendorapiSecureOutboundPaymentsTimelinesPost**](docs/SecureOutboundPaymentsAPI.md#vendorapisecureoutboundpaymentstimelinespost) | **Post** /vendorapi/secure/outboundPayments/timelines | This API gets outbound payment timelines
*SecureOutboundPaymentsAPI* | [**VendorapiSecureOutboundpaymentsCancelPost**](docs/SecureOutboundPaymentsAPI.md#vendorapisecureoutboundpaymentscancelpost) | **Post** /vendorapi/secure/outboundpayments/cancel | This API cancel outbound payment request
*SecureOutboundPaymentsAPI* | [**VendorapiSecureOutboundpaymentsDetailPost**](docs/SecureOutboundPaymentsAPI.md#vendorapisecureoutboundpaymentsdetailpost) | **Post** /vendorapi/secure/outboundpayments/detail | This API fetch outbound payment by paymentId
*SecureOutboundPaymentsAPI* | [**VendorapiSecureOutboundpaymentsPost**](docs/SecureOutboundPaymentsAPI.md#vendorapisecureoutboundpaymentspost) | **Post** /vendorapi/secure/outboundpayments | This API creates outbound payment request
*SecureOutboundPaymentsAPI* | [**VendorapiSecureOutboundpaymentsSearchPost**](docs/SecureOutboundPaymentsAPI.md#vendorapisecureoutboundpaymentssearchpost) | **Post** /vendorapi/secure/outboundpayments/search | This API gets all outbound payment
*SecurePaymentBatchingAPI* | [**SecureBatchesDetailsPost**](docs/SecurePaymentBatchingAPI.md#securebatchesdetailspost) | **Post** /secure/batches/details | This API is used for getting Secure Payment Batch Details
*SecurePaymentBatchingAPI* | [**SecureBatchesExecutePost**](docs/SecurePaymentBatchingAPI.md#securebatchesexecutepost) | **Post** /secure/batches/execute | This API execute on-demand batch transaction.
*SecurePaymentBatchingAPI* | [**SecureBatchesPost**](docs/SecurePaymentBatchingAPI.md#securebatchespost) | **Post** /secure/batches | This API is used for getting Secure Payment Batches
*SecurePaymentBatchingAPI* | [**SecureBatchesTimelinesPost**](docs/SecurePaymentBatchingAPI.md#securebatchestimelinespost) | **Post** /secure/batches/timelines | This API will returns batch timeline.
*SecurePaymentBatchingAPI* | [**SecureBatchesTransactionsCancelPost**](docs/SecurePaymentBatchingAPI.md#securebatchestransactionscancelpost) | **Post** /secure/batches/transactions/cancel | This API cancels transactions from an active batch.
*SecurePaymentIntentAPI* | [**SecurePaymentintentsExpirationsPost**](docs/SecurePaymentIntentAPI.md#securepaymentintentsexpirationspost) | **Post** /secure/paymentintents/expirations | This API expires the payment Intent or link.
*SecurePaymentIntentAPI* | [**SecurePaymentintentsPost**](docs/SecurePaymentIntentAPI.md#securepaymentintentspost) | **Post** /secure/paymentintents | This API is use to create Secure payment Intent.
*SecurePaymentLinksAPI* | [**SecurePaymentlinksDetailsPost**](docs/SecurePaymentLinksAPI.md#securepaymentlinksdetailspost) | **Post** /secure/paymentlinks/details | This API is used for getting Payment Links by PaymentLink ID
*SecurePaymentLinksAPI* | [**SecurePaymentlinksExpirationsPost**](docs/SecurePaymentLinksAPI.md#securepaymentlinksexpirationspost) | **Post** /secure/paymentlinks/expirations | This API is used for to set expired payment link
*SecurePaymentLinksAPI* | [**SecurePaymentlinksIdPut**](docs/SecurePaymentLinksAPI.md#securepaymentlinksidput) | **Put** /secure/paymentlinks/{id} | This API is used to update Payment Links
*SecurePaymentLinksAPI* | [**SecurePaymentlinksPost**](docs/SecurePaymentLinksAPI.md#securepaymentlinkspost) | **Post** /secure/paymentlinks | This API is used to create Payment Links
*SecurePaymentsAPI* | [**SecurePaymentsExportPost**](docs/SecurePaymentsAPI.md#securepaymentsexportpost) | **Post** /secure/payments/export | This API gets Secure payment by search criteria for the merchant.
*SecurePaymentsAPI* | [**SecurePaymentsPost**](docs/SecurePaymentsAPI.md#securepaymentspost) | **Post** /secure/payments | This API posts new Secure payment request for the merchant.
*SecurePaymentsAPI* | [**SecurePaymentsSearchPost**](docs/SecurePaymentsAPI.md#securepaymentssearchpost) | **Post** /secure/payments/search | This API gets Secure payment by search criteria for the merchant.
*SecurePaymentsAPI* | [**SecurePaymentsdetailsPost**](docs/SecurePaymentsAPI.md#securepaymentsdetailspost) | **Post** /secure/paymentsdetails | This API is used for getting details of Payments
*SecurePremiumFinanceLiteAPI* | [**SecureEpfliteQuotesGeneratePost**](docs/SecurePremiumFinanceLiteAPI.md#secureepflitequotesgeneratepost) | **Post** /secure/epflite/quotes/generate | This API is used to generate the quote from the provider.
*SecurePremiumFinanceLiteAPI* | [**SecureEpfliteQuotesLinkPost**](docs/SecurePremiumFinanceLiteAPI.md#secureepflitequoteslinkpost) | **Post** /secure/epflite/quotes/link | This API will return quotes created againsts a payment link.
*SecurePremiumFinanceLiteAPI* | [**SecureEpfliteQuotesPaymentlinksPost**](docs/SecurePremiumFinanceLiteAPI.md#secureepflitequotespaymentlinkspost) | **Post** /secure/epflite/quotes/paymentlinks | This API is used to create Payment Links
*SecureRefundsAPI* | [**SecureRefundsEligibilityPost**](docs/SecureRefundsAPI.md#securerefundseligibilitypost) | **Post** /secure/refunds/eligibility | This API return refund eligibility of a transaction.
*SecureRefundsAPI* | [**SecureRefundsPost**](docs/SecureRefundsAPI.md#securerefundspost) | **Post** /secure/refunds | This API will refund a transaction which has been settled by the processor.
*SecureReportsAPI* | [**SecureReportsDownloadsPost**](docs/SecureReportsAPI.md#securereportsdownloadspost) | **Post** /secure/reports/downloads | This API will add system report.
*SecureTokenLinksAPI* | [**SecureTokenlinksDetailsPost**](docs/SecureTokenLinksAPI.md#securetokenlinksdetailspost) | **Post** /secure/tokenlinks/details | This API is used for getting Token Links by TokenLink ID
*SecureTokenLinksAPI* | [**SecureTokenlinksExpirationsPost**](docs/SecureTokenLinksAPI.md#securetokenlinksexpirationspost) | **Post** /secure/tokenlinks/expirations | This API expires the token link.
*SecureTokenLinksAPI* | [**SecureTokenlinksListPost**](docs/SecureTokenLinksAPI.md#securetokenlinkslistpost) | **Post** /secure/tokenlinks/list | This API is used for getting all Token Links for Merchant
*SecureTokenLinksAPI* | [**SecureTokenlinksPost**](docs/SecureTokenLinksAPI.md#securetokenlinkspost) | **Post** /secure/tokenlinks | This API is use to create Secure Token Links
*SecureTokenLinksAPI* | [**SecureTokenlinksPut**](docs/SecureTokenLinksAPI.md#securetokenlinksput) | **Put** /secure/tokenlinks | This API will update the expireIn and paymentType of Token Link.
*SecureTokenManagementAPI* | [**SecureTokensActivationsDelete**](docs/SecureTokenManagementAPI.md#securetokensactivationsdelete) | **Delete** /secure/tokens/activations | This API is used for deactivating merchant token securely
*SecureTokenManagementAPI* | [**SecureTokensDetailsPost**](docs/SecureTokenManagementAPI.md#securetokensdetailspost) | **Post** /secure/tokens/details | This API is used for getting details of Merchant Token by Token link.
*SecureVendorManagementAPI* | [**VendorapiSecureMerchantsVendorsDeletePost**](docs/SecureVendorManagementAPI.md#vendorapisecuremerchantsvendorsdeletepost) | **Post** /vendorapi/secure/merchants/vendors/delete | This API deletes vendor into system
*SecureVendorManagementAPI* | [**VendorapiSecureMerchantsVendorsDetailsPost**](docs/SecureVendorManagementAPI.md#vendorapisecuremerchantsvendorsdetailspost) | **Post** /vendorapi/secure/merchants/vendors/details | This API gets details of particular vendor
*SecureVendorManagementAPI* | [**VendorapiSecureMerchantsVendorsEditPost**](docs/SecureVendorManagementAPI.md#vendorapisecuremerchantsvendorseditpost) | **Post** /vendorapi/secure/merchants/vendors/edit | This API Updates the existing vendor
*SecureVendorManagementAPI* | [**VendorapiSecureMerchantsVendorsPost**](docs/SecureVendorManagementAPI.md#vendorapisecuremerchantsvendorspost) | **Post** /vendorapi/secure/merchants/vendors | This API creates vendor into system
*SecureVendorManagementAPI* | [**VendorapiSecureMerchantsVendorsSearchPost**](docs/SecureVendorManagementAPI.md#vendorapisecuremerchantsvendorssearchpost) | **Post** /vendorapi/secure/merchants/vendors/search | This API returns list of all the Vendors of Merchant
*SecureVendorManagementAPI* | [**VendorapiSecureMerchantsVendorsSuspendPost**](docs/SecureVendorManagementAPI.md#vendorapisecuremerchantsvendorssuspendpost) | **Post** /vendorapi/secure/merchants/vendors/suspend | This API suspends vendor into system
*SecureVendorManagementAPI* | [**VendorapiSecureMerchantsVendorsTimelinePost**](docs/SecureVendorManagementAPI.md#vendorapisecuremerchantsvendorstimelinepost) | **Post** /vendorapi/secure/merchants/vendors/timeline | This API gets timeline of particular vendor
*SecureVendorManagementAPI* | [**VendorapiSecureMerchantsVendorsUnsuspendPost**](docs/SecureVendorManagementAPI.md#vendorapisecuremerchantsvendorsunsuspendpost) | **Post** /vendorapi/secure/merchants/vendors/unsuspend | This API unsuspends vendor into system
*SecureVoidsAPI* | [**SecureCancellationsPost**](docs/SecureVoidsAPI.md#securecancellationspost) | **Post** /secure/cancellations | This API cancel a transaction.


</details>

---

## Models

<details>
  <summary>Click to view all models</summary>


 - [BankDetailDto](docs/BankDetailDto.md)
 - [CancelPaymentRequestDTO](docs/CancelPaymentRequestDTO.md)
 - [DataDto](docs/DataDto.md)
 - [GetQuoteKeyRequest](docs/GetQuoteKeyRequest.md)
 - [GetQuoteRequest](docs/GetQuoteRequest.md)
 - [HeadingDto](docs/HeadingDto.md)
 - [MerchantTransactionEntityResponse](docs/MerchantTransactionEntityResponse.md)
 - [MerchantTransactionEntityResponseDataInner](docs/MerchantTransactionEntityResponseDataInner.md)
 - [OutboundPaymentTimelineResponseDTOInner](docs/OutboundPaymentTimelineResponseDTOInner.md)
 - [PFCheckEndorsementsRequest](docs/PFCheckEndorsementsRequest.md)
 - [PFCheckEndorsementsResponse](docs/PFCheckEndorsementsResponse.md)
 - [PFCheckEndorsementsResponseItem](docs/PFCheckEndorsementsResponseItem.md)
 - [PFCheckEndorsementsResponseItemPoliciesInner](docs/PFCheckEndorsementsResponseItemPoliciesInner.md)
 - [PFEndorsementRequest](docs/PFEndorsementRequest.md)
 - [PFEndorsementRequestQuote](docs/PFEndorsementRequestQuote.md)
 - [PFEndorsementRequestQuoteAgent](docs/PFEndorsementRequestQuoteAgent.md)
 - [PFEndorsementRequestQuoteAgentAddress](docs/PFEndorsementRequestQuoteAgentAddress.md)
 - [PFEndorsementRequestQuoteCommunication](docs/PFEndorsementRequestQuoteCommunication.md)
 - [PFEndorsementRequestQuoteDetails](docs/PFEndorsementRequestQuoteDetails.md)
 - [PFEndorsementRequestQuoteDetailsRecurringACH](docs/PFEndorsementRequestQuoteDetailsRecurringACH.md)
 - [PFEndorsementRequestQuoteInsured](docs/PFEndorsementRequestQuoteInsured.md)
 - [PFEndorsementRequestQuoteInsuredAddress](docs/PFEndorsementRequestQuoteInsuredAddress.md)
 - [PFEndorsementRequestQuotePoliciesInner](docs/PFEndorsementRequestQuotePoliciesInner.md)
 - [PFEndorsementRequestQuotePoliciesInnerCompany](docs/PFEndorsementRequestQuotePoliciesInnerCompany.md)
 - [PFEndorsementRequestQuotePoliciesInnerGa](docs/PFEndorsementRequestQuotePoliciesInnerGa.md)
 - [PFEndorsementRequestQuotePoliciesInnerPolicyFeeInner](docs/PFEndorsementRequestQuotePoliciesInnerPolicyFeeInner.md)
 - [PFEndorsementRequestQuotePoliciesInnerTotalPayFundingInner](docs/PFEndorsementRequestQuotePoliciesInnerTotalPayFundingInner.md)
 - [PFEndorsementResponse](docs/PFEndorsementResponse.md)
 - [PFEndorsementResponseItem](docs/PFEndorsementResponseItem.md)
 - [PFEndorsementResponseItemPaymentIntent](docs/PFEndorsementResponseItemPaymentIntent.md)
 - [PFEndorsementResponseItemPaymentIntentIntent](docs/PFEndorsementResponseItemPaymentIntentIntent.md)
 - [PFEndorsementResponseItemQuote](docs/PFEndorsementResponseItemQuote.md)
 - [PFEndorsementResponseItemQuoteESignResult](docs/PFEndorsementResponseItemQuoteESignResult.md)
 - [PFGenerateQuoteResponse](docs/PFGenerateQuoteResponse.md)
 - [PFGenerateQuoteResponseItem](docs/PFGenerateQuoteResponseItem.md)
 - [PFGenerateQuoteResponseItemESignResult](docs/PFGenerateQuoteResponseItemESignResult.md)
 - [PFLiteGenerateQuoteResponse](docs/PFLiteGenerateQuoteResponse.md)
 - [PFLiteGenerateQuoteResponseItem](docs/PFLiteGenerateQuoteResponseItem.md)
 - [PFLiteGenerateQuoteResponseItemESignResult](docs/PFLiteGenerateQuoteResponseItemESignResult.md)
 - [PFLiteGetQuoteRequest](docs/PFLiteGetQuoteRequest.md)
 - [PFLitePaymentLinkRequest](docs/PFLitePaymentLinkRequest.md)
 - [PFLitePaymentLinkRequestCallbackParameters](docs/PFLitePaymentLinkRequestCallbackParameters.md)
 - [PFLitePaymentLinkRequestCustomersInner](docs/PFLitePaymentLinkRequestCustomersInner.md)
 - [PFLitePaymentLinkRequestCustomersInnerAddress](docs/PFLitePaymentLinkRequestCustomersInnerAddress.md)
 - [PFLitePaymentLinkRequestReferenceDataListInner](docs/PFLitePaymentLinkRequestReferenceDataListInner.md)
 - [PFLitePaymentLinkRequestSettings](docs/PFLitePaymentLinkRequestSettings.md)
 - [PFLiteQuoteByPaymentLinkResponse](docs/PFLiteQuoteByPaymentLinkResponse.md)
 - [PFLiteQuoteByPaymentLinkResponsePoliciesInner](docs/PFLiteQuoteByPaymentLinkResponsePoliciesInner.md)
 - [PFLiteQuoteByPaymentLinkResponsePoliciesInnerCarrier](docs/PFLiteQuoteByPaymentLinkResponsePoliciesInnerCarrier.md)
 - [PFLiteSecureQuoteRequest](docs/PFLiteSecureQuoteRequest.md)
 - [PFLiteSecureQuoteRequestInsured](docs/PFLiteSecureQuoteRequestInsured.md)
 - [PFLiteSecureQuoteRequestInsuredAddress](docs/PFLiteSecureQuoteRequestInsuredAddress.md)
 - [PFLiteSecureQuoteRequestMerchant](docs/PFLiteSecureQuoteRequestMerchant.md)
 - [PFLiteSecureQuoteRequestPoliciesInner](docs/PFLiteSecureQuoteRequestPoliciesInner.md)
 - [PFLiteSecureQuoteRequestPoliciesInnerCarrier](docs/PFLiteSecureQuoteRequestPoliciesInnerCarrier.md)
 - [PFLiteSecureQuoteRequestProgram](docs/PFLiteSecureQuoteRequestProgram.md)
 - [PFPolicyUpdateRequestDTO](docs/PFPolicyUpdateRequestDTO.md)
 - [PFPolicyUpdateResponse](docs/PFPolicyUpdateResponse.md)
 - [PFQuoteBookingRequest](docs/PFQuoteBookingRequest.md)
 - [PFQuoteEsignRequest](docs/PFQuoteEsignRequest.md)
 - [PFRetrievePFARequest](docs/PFRetrievePFARequest.md)
 - [PFRetrievePFARequestDTO](docs/PFRetrievePFARequestDTO.md)
 - [PFUpdatePFARequestDTO](docs/PFUpdatePFARequestDTO.md)
 - [PFUpdatePFAResponse](docs/PFUpdatePFAResponse.md)
 - [PagePaymentListResponseDTO](docs/PagePaymentListResponseDTO.md)
 - [PagePaymentListResponseDTODataInner](docs/PagePaymentListResponseDTODataInner.md)
 - [PageVendorResponseDTO](docs/PageVendorResponseDTO.md)
 - [PageVendorResponseDTODataInner](docs/PageVendorResponseDTODataInner.md)
 - [PaymentBatchCancellationRequest](docs/PaymentBatchCancellationRequest.md)
 - [PaymentBatchDetailsResponse](docs/PaymentBatchDetailsResponse.md)
 - [PaymentBatchDetailsResponseTransactionDetailsInner](docs/PaymentBatchDetailsResponseTransactionDetailsInner.md)
 - [PaymentBatchEventLogResponse](docs/PaymentBatchEventLogResponse.md)
 - [PaymentBatchResponse](docs/PaymentBatchResponse.md)
 - [PaymentBatchResponseDataInner](docs/PaymentBatchResponseDataInner.md)
 - [PaymentDetailResponseDTO](docs/PaymentDetailResponseDTO.md)
 - [PaymentIntentExpiresResponse](docs/PaymentIntentExpiresResponse.md)
 - [PaymentIntentRequest](docs/PaymentIntentRequest.md)
 - [PaymentIntentRequestCustomersInner](docs/PaymentIntentRequestCustomersInner.md)
 - [PaymentIntentRequestIntent](docs/PaymentIntentRequestIntent.md)
 - [PaymentIntentRequestPfr](docs/PaymentIntentRequestPfr.md)
 - [PaymentIntentRequestReferenceDataListInner](docs/PaymentIntentRequestReferenceDataListInner.md)
 - [PaymentIntentRequestSplitsInner](docs/PaymentIntentRequestSplitsInner.md)
 - [PaymentIntentResponse](docs/PaymentIntentResponse.md)
 - [PaymentIntentResponseCustomersInner](docs/PaymentIntentResponseCustomersInner.md)
 - [PaymentLinkExpiresResponse](docs/PaymentLinkExpiresResponse.md)
 - [PaymentLinkRequest](docs/PaymentLinkRequest.md)
 - [PaymentLinkRequestSettings](docs/PaymentLinkRequestSettings.md)
 - [PaymentLinkRequestSettingsIntent](docs/PaymentLinkRequestSettingsIntent.md)
 - [PaymentLinkResponse](docs/PaymentLinkResponse.md)
 - [PaymentLinkResponseCallbackParameters](docs/PaymentLinkResponseCallbackParameters.md)
 - [PaymentLinkResponseCustomersInner](docs/PaymentLinkResponseCustomersInner.md)
 - [PaymentLinkResponseCustomersInnerAccountsInner](docs/PaymentLinkResponseCustomersInnerAccountsInner.md)
 - [PaymentLinkResponseDisplaySettings](docs/PaymentLinkResponseDisplaySettings.md)
 - [PaymentLinkResponseDisplaySettingsIntent](docs/PaymentLinkResponseDisplaySettingsIntent.md)
 - [PaymentLinkResponseLineItemsInner](docs/PaymentLinkResponseLineItemsInner.md)
 - [PaymentLinkResponsePaymentsInner](docs/PaymentLinkResponsePaymentsInner.md)
 - [PaymentLinkResponseReferenceDataListInner](docs/PaymentLinkResponseReferenceDataListInner.md)
 - [PaymentListResponseDTO](docs/PaymentListResponseDTO.md)
 - [PaymentRequest](docs/PaymentRequest.md)
 - [PaymentRequestDetailDTO](docs/PaymentRequestDetailDTO.md)
 - [PaymentRequestDto](docs/PaymentRequestDto.md)
 - [PaymentRequestDtoData](docs/PaymentRequestDtoData.md)
 - [PaymentRequestDtoDataRemittanceData](docs/PaymentRequestDtoDataRemittanceData.md)
 - [PaymentRequestTenderInfo](docs/PaymentRequestTenderInfo.md)
 - [PaymentResponseDto](docs/PaymentResponseDto.md)
 - [PaymentTimeLineRequestDto](docs/PaymentTimeLineRequestDto.md)
 - [QuoteRequest](docs/QuoteRequest.md)
 - [QuoteRequestAgent](docs/QuoteRequestAgent.md)
 - [QuoteRequestAgentAddress](docs/QuoteRequestAgentAddress.md)
 - [QuoteRequestDetails](docs/QuoteRequestDetails.md)
 - [QuoteRequestInsured](docs/QuoteRequestInsured.md)
 - [QuoteRequestInsuredAddress](docs/QuoteRequestInsuredAddress.md)
 - [QuoteRequestPoliciesInner](docs/QuoteRequestPoliciesInner.md)
 - [QuoteRequestPoliciesInnerCompany](docs/QuoteRequestPoliciesInnerCompany.md)
 - [QuoteRequestPoliciesInnerGa](docs/QuoteRequestPoliciesInnerGa.md)
 - [QuoteRequestPoliciesInnerGaAddress](docs/QuoteRequestPoliciesInnerGaAddress.md)
 - [QuoteResponse](docs/QuoteResponse.md)
 - [RefundEligibility](docs/RefundEligibility.md)
 - [RemittanceDataDto](docs/RemittanceDataDto.md)
 - [ReportDownloadRequest](docs/ReportDownloadRequest.md)
 - [RowDto](docs/RowDto.md)
 - [SecureBatchExecuteRequest](docs/SecureBatchExecuteRequest.md)
 - [SecureCancelledTransactionResponse](docs/SecureCancelledTransactionResponse.md)
 - [SecureMerchantTokenShortResponse](docs/SecureMerchantTokenShortResponse.md)
 - [SecurePaymentBatchDetailsRequest](docs/SecurePaymentBatchDetailsRequest.md)
 - [SecurePaymentDetailsRequest](docs/SecurePaymentDetailsRequest.md)
 - [SecurePaymentLinkRequest](docs/SecurePaymentLinkRequest.md)
 - [SecureTokenLinkByIdResponse](docs/SecureTokenLinkByIdResponse.md)
 - [SecureTokenLinkByIdResponseAccountToken](docs/SecureTokenLinkByIdResponseAccountToken.md)
 - [SecureTokenLinkByIdResponseTimeLineInner](docs/SecureTokenLinkByIdResponseTimeLineInner.md)
 - [SecureTokenLinkExpiredResponse](docs/SecureTokenLinkExpiredResponse.md)
 - [SecureTokenLinkRequest](docs/SecureTokenLinkRequest.md)
 - [SecureTokenLinkResponse](docs/SecureTokenLinkResponse.md)
 - [SecureTokenLinkResponseCustomersInner](docs/SecureTokenLinkResponseCustomersInner.md)
 - [SecureTokenLinkResponseIntent](docs/SecureTokenLinkResponseIntent.md)
 - [SecureTokenLinkUpdateRequest](docs/SecureTokenLinkUpdateRequest.md)
 - [SecureTransactionCancelRequest](docs/SecureTransactionCancelRequest.md)
 - [SecureTransactionDetailDTO](docs/SecureTransactionDetailDTO.md)
 - [SecureTransactionDetailDTOTenderInfo](docs/SecureTransactionDetailDTOTenderInfo.md)
 - [SecureTransactionRefundRequest](docs/SecureTransactionRefundRequest.md)
 - [SecureUpdatePaymentLinkRequest](docs/SecureUpdatePaymentLinkRequest.md)
 - [SecureUpdatePaymentLinkRequestSettings](docs/SecureUpdatePaymentLinkRequestSettings.md)
 - [SecureUpdatePaymentLinkRequestSettingsIntent](docs/SecureUpdatePaymentLinkRequestSettingsIntent.md)
 - [SecureVendorRequestDTO](docs/SecureVendorRequestDTO.md)
 - [SecureVendorResponseDTO](docs/SecureVendorResponseDTO.md)
 - [SecureVendorResponseDTORemittanceAddress](docs/SecureVendorResponseDTORemittanceAddress.md)
 - [SecureVendorStatusRequestDTO](docs/SecureVendorStatusRequestDTO.md)
 - [SecureVendorTimelineRequestDTO](docs/SecureVendorTimelineRequestDTO.md)
 - [SecureVendorUpdateRequestDTO](docs/SecureVendorUpdateRequestDTO.md)
 - [SecureVendorUpdateRequestDTORemittanceAddress](docs/SecureVendorUpdateRequestDTORemittanceAddress.md)
 - [TokenLinkResponse](docs/TokenLinkResponse.md)
 - [TokenLinkResponseDataInner](docs/TokenLinkResponseDataInner.md)
 - [TokenLinkSecureRequest](docs/TokenLinkSecureRequest.md)
 - [TokenLinkSecureRequestCustomersInner](docs/TokenLinkSecureRequestCustomersInner.md)
 - [TokenLinkSecureRequestIntent](docs/TokenLinkSecureRequestIntent.md)
 - [TokenRequest](docs/TokenRequest.md)
 - [TransactionDetailResponse](docs/TransactionDetailResponse.md)
 - [TransactionDetailResponseSplitsInner](docs/TransactionDetailResponseSplitsInner.md)
 - [TransactionDetailResponseTenderInfo](docs/TransactionDetailResponseTenderInfo.md)
 - [TransactionPaymentResponse](docs/TransactionPaymentResponse.md)
 - [TransactionPaymentResponseAchTenderInfo](docs/TransactionPaymentResponseAchTenderInfo.md)
 - [TransactionPaymentResponseBillingContact](docs/TransactionPaymentResponseBillingContact.md)
 - [TransactionPaymentResponseBillingContactAddress](docs/TransactionPaymentResponseBillingContactAddress.md)
 - [TransactionPaymentResponseBillingContactName](docs/TransactionPaymentResponseBillingContactName.md)
 - [TransactionPaymentResponseCcTenderInfo](docs/TransactionPaymentResponseCcTenderInfo.md)
 - [TransactionPaymentResponseRefundTransactions](docs/TransactionPaymentResponseRefundTransactions.md)
 - [TransactionPaymentResponseRefundTransactionsDataInner](docs/TransactionPaymentResponseRefundTransactionsDataInner.md)
 - [TransactionPaymentResponseTransactionEntitySplitResponsesInner](docs/TransactionPaymentResponseTransactionEntitySplitResponsesInner.md)
 - [TransactionPaymentResponseTransactionResult](docs/TransactionPaymentResponseTransactionResult.md)
 - [TransactionRefundEligibilityRequest](docs/TransactionRefundEligibilityRequest.md)
 - [UpdateIntentRequest](docs/UpdateIntentRequest.md)
 - [VendorRequestDTO](docs/VendorRequestDTO.md)
 - [VendorRequestDTOPhysicalAddress](docs/VendorRequestDTOPhysicalAddress.md)
 - [VendorRequestDTORemittanceAddress](docs/VendorRequestDTORemittanceAddress.md)
 - [VendorResponseDTO](docs/VendorResponseDTO.md)
 - [VendorResponseDTORemittanceAddress](docs/VendorResponseDTORemittanceAddress.md)
 - [VendorResponseDTOTemplate](docs/VendorResponseDTOTemplate.md)
 - [VendorResponseDTOVerificationResultsInner](docs/VendorResponseDTOVerificationResultsInner.md)
 - [VendorTimelineResponseListInner](docs/VendorTimelineResponseListInner.md)
 - [VerificationEntityRequest](docs/VerificationEntityRequest.md)
 - [VerifyBankAccountRequest](docs/VerifyBankAccountRequest.md)
 - [VerifyBankAccountRequestBankAccountEntity](docs/VerifyBankAccountRequestBankAccountEntity.md)
 - [VerifyBankAccountResponse](docs/VerifyBankAccountResponse.md)
 - [VerifyBankAccountResponseHttpResponse](docs/VerifyBankAccountResponseHttpResponse.md)

</details>

---

## Authorization

Authentication is handled via API keys in HTTP headers:

| Key           | Location | Description             |
| ------------- | -------- | ----------------------- |
| **x-api-key** | Header   | Your API key            |
| **x-app-key** | Header   | Your App key            |
| **x-version** | Header   | API version (e.g., 2.3) |
| **origin**    | Header   | Your public IP address  |

Example of providing API keys in context:

```go
auth := context.WithValue(
    context.Background(),
    openapi.ContextAPIKeys,
    map[string]openapi.APIKey{
        "x-api-key": {Key: "YOUR_API_KEY"},
        "x-app-key": {Key: "YOUR_APP_KEY"},
        "x-version": {Key: "2.3"},
        "origin":    {Key: "YOUR_ORIGIN"},
    },
)
```

---

## Support & Versioning

* **API Environments:** Use UAT for testing; switch to Production only after validation.
* **Issues:** Report bugs or request features via the [GitHub Issues](https://github.com/anddone-kit/AndDone-SecureAPI-ClientLibrary-Go) page.
