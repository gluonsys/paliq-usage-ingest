package templates

import (
	"paliq-usage/internal/pkg/entities"
)

const accountDueInvoiceSubject = `Due Invoice {{.BillNumber}}`

const accountDueInvoiceHtml = `Hello {{.Name}},
You have an invoice due.
`

const accountDueInvoiceText = `Hello {{.Name}},
You have an invoice due.
`

var AccountDueInvoice = entities.EmailTemplate{
	TemplateName:           "account_due_invoice",
	SubjectTemplate:        accountDueInvoiceSubject,
	HtmlTemplate:           accountDueInvoiceHtml,
	TextTemplate:           accountDueInvoiceText,
	SubjectWrapperTemplate: subjectWrapper,
	HtmlWrapperTemplate:    htmlWrapper,
	TextWrapperTemplate:    textWrapper,
}
