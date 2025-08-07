package usage_bill_creator

const billTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Title</title>
</head>
<body>
<header class="clearfix" >
    <div id="logo">
        <img src="logo.png">
    </div>
    <div id="company">
        <h2 class="name">{{.CompanyName}}</h2>
        <div>{{.CompanyAddress.Line1}} </div>
        <div>{{.CompanyAddress.City}}, {{.CompanyAddress.State}} {{.CompanyAddress.Zip}}, {{.CompanyAddress.Country}}</div>
    </div>
    </div>
</header>
<main>
    {{$currency := .CurrencySymbol}}
    <div id="details" class="clearfix">
        <div id="client">
            <div>Client Account:</div>
            <h2 style="margin-top: 2px">{{.ExternalCustomerID}}</h2>
            <div>Billing Address:</div>
            <h2 class="name" style="margin-top: 2px">{{.CustomerName}}</h2>
            <div class="address">{{.CustomerAddress.Line1}}</div>
            <div>{{.CustomerAddress.City}}, {{.CustomerAddress.State}} {{.CustomerAddress.Zip}}, {{.CustomerAddress.Country}}</div>
        </div>
        <div id="invoice">
            <h2 style="margin-bottom: 2px">Invoice Summary</h2>
            <div class="date" >Invoice Number:  {{.BillNumber}}</div>
            <div class="date">Date of Invoice: {{formatDate .BillingDate}}</div>
            <div class="date">Due Date: {{formatDate .DueDate}}</div>
            <div class="date">Amount Due: {{$currency}}{{.Total}}</div>
        </div>
    </div>
    <table>
        <thead>
        <tr><th>Summary Bill</th><th></th></tr>
        </thead>
        <tbody>
        <tr>
            <td style="color: darkorange"> CompanyName Service Charges</td>
            <td style="text-align: right">{{$currency}}{{.Total}}</td>
        </tr>
        <tr>
            <td >Charges</td>
            <td style="text-align: right">{{$currency}}{{.Charges}}</td>
        </tr>
        <tr>
            <td> Discount</td>
            <td style="text-align: right">{{$currency}}{{.Discount}}</td>
        </tr>
        <tr>
            <td> Credits</td>
            <td style="text-align: right">{{$currency}}{{.Credits}}</td>
        </tr>
        <tr>
            <td> Tax</td>
            <td style="text-align: right">{{$currency}}{{.Tax}}</td>
        </tr>
        </tbody>
        <tfoot>
        <tr>
            <td>Invoice Total</td> <td style="text-align: right">{{$currency}}{{.Total}}</td>
        </tr>
        </tfoot>
    </table>
    <table>
        <thead>
        <tr><th>Detailed Bill</th><th></th></tr>
        </thead>
        <tbody>
        {{range $serviceBill := .BilledServices}}
        <tr>
            <td style="color: darkorange"> {{.ServiceName}} {{serviceDescription .BilledMeters}}</td>
            <td style="text-align: right">{{$currency}}{{sub .Charges .Discount}}</td>
        </tr>
        <tr>
            <td >Charges</td>
            <td style="text-align: right">{{$currency}}{{.Charges}}</td>
        </tr>
        <tr>
            <td> Discount</td>
            <td style="text-align: right">{{$currency}}{{.Discount}}</td>
        </tr>
        {{end}}
        </tbody>
        <tfoot>
        <tr style="border-bottom: 1px solid  #FFFFFF">
            <td style="border-bottom: 1px dashed  #FFFFFF">Total Tax</td>
            <td style="border-bottom: 1px dashed  #FFFFFF;text-align: right">{{$currency}}{{.Tax}}</td>
        </tr>
        <tr>
            <td>Invoice Total</td> <td style="text-align: right">{{$currency}}{{.Total}}</td>
        </tr>
        </tfoot>
    </table>
</main>
</body>

<style>

    @font-face {
        font-family: SourceSansPro;
        src: url("https://s3.console.aws.amazon.com/s3/object/paliq-temp?region=us-west-2&prefix=SourceSansPro-Regular.ttf");
    }

    .clearfix:after {
        content: "";
        display: table;
        clear: both;
    }

    a {
        color: #0087C3;
        text-decoration: none;
    }

    body {
        position: relative;
        width: 21cm;
        height: 29.7cm;
        margin: 0 auto;
        font-family: Arial, sans-serif;
        font-size: 14px;
        font-family: SourceSansPro;
    }

    header {
        padding: 10px 0;
        margin-bottom: 20px;
        border-bottom: 2px solid #AAAAAA;
    }

    #logo {
        float: left;
        margin-top: 8px;
    }

    #logo img {
        height: 70px;
    }

    #company {
        float: right;
        text-align: right;
    }


    #details {
        margin-bottom: 50px;
    }

    #client {
        margin-top: 0px;
        padding-left: 6px;
        border-left: 6px solid #0087C3;
        float: left;
    }

    #client .to {
        color: #777777;
        margin-top: 0;
    }

    h2.name {
        font-size: 1.4em;
        font-weight: normal;
        margin: 0;
    }

    #invoice {
        float: right;
        text-align: right;
    }

    #invoice h1 {
        color: #0087C3;
        font-size: 2.4em;
        line-height: 1em;
        font-weight: normal;
        margin: 0  0 10px 0;
    }

    #invoice .date {
        font-size: 1.1em;
        color: #777777;
    }

    table {
        width: 100%;
        border-collapse: separate;
        border-spacing: 0;
        margin-bottom: 20px;
        border: 1px solid bisque;
    }

    table thead{
        background-color: lightsteelblue;
        color: black;
        text-align: left;
    }

    table th {
        padding: 10px;
        text-align: left;
        border-bottom: 1px solid #FFFFFF;
    }
    table td {
        padding: 10px;
        background: #EEEEEE;
        text-align: left;
        border-bottom: 1px solid  #FFFFFF;;
    }

    table th {
        white-space: nowrap;
        font-weight: normal;
    }



    table td h3{
        color: teal;
        font-size: 1.2em;
        font-weight: normal;
        margin: 0 0 0.2em 0;
    }

    table tfoot {
        background-color: lightsteelblue;
        color: black;
        text-align: left;
    }
    table tfoot td {
        padding: 10px;
        background: bisque;
        border-bottom: 1px;
        font-size: 1.2em;
        white-space: nowrap;
    }

    #thanks{
        font-size: 2em;
        margin-bottom: 50px;
    }

    #notices{
        padding-left: 6px;
        border-left: 6px solid #0087C3;
    }

    #notices .notice {
        font-size: 1.2em;
    }

    footer {
        color: #777777;
        width: 100%;
        height: 30px;
        position: absolute;
        bottom: 0;
        border-top: 1px solid #AAAAAA;
        padding: 8px 0;
        text-align: center;
    }

</style>

</html>`
