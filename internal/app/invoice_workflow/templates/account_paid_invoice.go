package templates

import "paliq-usage/internal/pkg/entities"

const accountPaidInvoiceSubject = `Invoice {{.BillNumber}} Paid`

const accountPaidInvoiceHtml = `Hello {{.Name}},
Thank you for paying the invoice.
`

const accountPaidInvoiceText = `Hello {{.Name}},
Thank you for paying the invoice.
`

var AccountPaidInvoice = entities.EmailTemplate{
	TemplateName:           "account_paid_invoice",
	SubjectTemplate:        accountPaidInvoiceSubject,
	HtmlTemplate:           accountPaidInvoiceHtml,
	TextTemplate:           accountPaidInvoiceText,
	SubjectWrapperTemplate: subjectWrapper,
	HtmlWrapperTemplate:    htmlWrapper,
	TextWrapperTemplate:    textWrapper,
}
