package quickbooks

import (
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A payment with no lines is unapplied, and sends the accounts receivable
// account it is booked against.
func TestCreatePaymentSendsARAccount(t *testing.T) {
	client, _ := NewTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		assert.JSONEq(t, `{
			"CustomerRef": {"value": "1"},
			"TotalAmt": 5.00,
			"DepositToAccountRef": {"value": "36"},
			"ARAccountRef": {"value": "84"}
		}`, string(body))
		_, _ = w.Write([]byte(`{"Payment":{"Id":"90","TotalAmt":5.00,"UnappliedAmt":5.00,"ARAccountRef":{"value":"84"}}}`))
	})

	payment, err := client.CreatePayment(&PaymentCreateInput{
		CustomerRef:         ReferenceType{NameValue: NameValue{Value: "1"}},
		TotalAmt:            "5.00",
		DepositToAccountRef: &ReferenceType{NameValue: NameValue{Value: "36"}},
		ARAccountRef:        &ReferenceType{NameValue: NameValue{Value: "84"}},
	})
	require.NoError(t, err)

	require.NotNil(t, payment.ARAccountRef)
	assert.Equal(t, "84", payment.ARAccountRef.Value)
}

// A payment in a foreign currency sends its currency and the rate it was
// paid at, and reads them back.
func TestCreatePaymentSendsCurrency(t *testing.T) {
	client, _ := NewTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		assert.JSONEq(t, `{
			"CustomerRef": {"value": "1"},
			"TotalAmt": 900.00,
			"DepositToAccountRef": {"value": "36"},
			"CurrencyRef": {"value": "EUR"},
			"ExchangeRate": 1.3333333
		}`, string(body))
		_, _ = w.Write([]byte(`{"Payment":{"Id":"91","TotalAmt":900.00,"CurrencyRef":{"value":"EUR"},"ExchangeRate":1.3333333}}`))
	})

	payment, err := client.CreatePayment(&PaymentCreateInput{
		CustomerRef:         ReferenceType{NameValue: NameValue{Value: "1"}},
		TotalAmt:            "900.00",
		DepositToAccountRef: &ReferenceType{NameValue: NameValue{Value: "36"}},
		CurrencyRef:         &ReferenceType{NameValue: NameValue{Value: "EUR"}},
		ExchangeRate:        "1.3333333",
	})
	require.NoError(t, err)

	require.NotNil(t, payment.CurrencyRef)
	assert.Equal(t, "EUR", payment.CurrencyRef.Value)
	assert.Equal(t, "1.3333333", payment.ExchangeRate.String())
}

// A payment names the deposit that holds it, in a list as when read by ID;
// one no deposit holds names none.
func TestListPaymentsReadsTheirDeposit(t *testing.T) {
	client, _ := NewTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"QueryResponse":{"Payment":[
			{"Id":"116","TotalAmt":80.00,"DepositToAccountRef":{"value":"4"},"LinkedTxn":[{"TxnId":"121","TxnType":"Deposit"}]},
			{"Id":"120","TotalAmt":10.00,"DepositToAccountRef":{"value":"4"}}
		],"startPosition":1,"maxResults":2}}`))
	})

	page, err := client.ListPayments("", 10)
	require.NoError(t, err)

	require.Len(t, page.Items, 2)
	assert.Equal(t, []LinkedTxn{{TxnID: "121", TxnType: "Deposit"}}, page.Items[0].LinkedTxn)
	assert.Empty(t, page.Items[1].LinkedTxn)
}
