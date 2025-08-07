package templates

import "paliq-usage/internal/pkg/entities"

const accountNewInvoiceSubject = `New Invoice {{.BillNumber}}`

const accountNewInvoiceHtml = `Hello {{.Name}},
You have a new invoice.
`

const accountNewInvoiceText = `Hello {{.Name}},
You have a new invoice.
`

var AccountNewInvoice = entities.EmailTemplate{
	TemplateName:           "account_new_invoice",
	SubjectTemplate:        accountNewInvoiceSubject,
	HtmlTemplate:           accountNewInvoiceHtml,
	TextTemplate:           accountNewInvoiceText,
	SubjectWrapperTemplate: subjectWrapper,
	HtmlWrapperTemplate:    htmlWrapper,
	TextWrapperTemplate:    textWrapper,
}
