-- name: GetAccount :one
SELECT * FROM accounts where company_id = $1 and uid = $2;
-- name: ListCustomers :many
SELECT * FROM accounts where company_id = $1;
-- name: GetCustomerByExternalID :one
SELECT ID,UID,NAME,INVOICE_EMAIL FROM ACCOUNTS WHERE COMPANY_ID=$1 AND EXTERNAL_GUID=$2;
-- name: GetCompanyPricingPlans :many
SELECT pp.id, pp.uid, pp.name, pp.description, pp.status, pp.plan_duration_months, pp.billing_duration_months,pp.billing_cycle_months,
       pp.plan_location, pp.currency, pp.additional_comments, pp.plan_json, ca.external_guid, ca.account_name
FROM PRICING_PLANS pp join (
    select ap.plan_id,a.external_guid,a.name as account_name from account_plans ap join accounts a on ap.account_uid = a.uid where a.company_id = $1
    ) ca on ca.plan_id=pp.uid order by ca.external_guid;
-- name: GetPricingPlan :one
SELECT * FROM PRICING_PLANS WHERE COMPANY_ID=$1 AND UID=$2;
-- name: GetPricingPlans :many
SELECT * FROM PRICING_PLANS WHERE COMPANY_ID=$1 AND UID=ANY($2::uuid[]);
-- name: GetAccountPlan :one
SELECT * FROM ACCOUNT_PLANS WHERE COMPANY_ID=$1 AND UID=$2;
-- name: UpdateAccountPlanStatus :exec
UPDATE ACCOUNT_PLANS SET STATUS = $4 , date_updated = $3 WHERE COMPANY_ID = $1 AND UID=$2 ;
-- name: UpdateAccountPlanBillingScheduleStatus :exec
UPDATE ACCOUNT_PLANS SET BILLING_SCHEDULE_STATUS = $3 WHERE COMPANY_ID = $1 AND UID=$2;
-- name: GetCustomerActivePricingPlans :many
SELECT apo.company_id, apo.account_uid,apo.external_guid,pp.name,apo.plan_id,apo.account_plan_uid,
       pp.status,pp.plan_type, pp.currency,pp.plan_json,apo.salesorder,
       apo.payment_terms,apo.start_date,apo.end_date,
       pp.billing_duration_months,pp.billing_cycle_months,
       apo.billing_currency,apo.sales_tax_percent, apo.discount_percent
FROM pricing_plans pp inner join
    (
    select ap.company_id, ap.account_uid, a.external_guid,
           ap.plan_id,ap.uid as account_plan_uid,ap.salesorder,
           ap.payment_terms,ap.start_date,ap.end_date,
           ap.billing_currency,ap.sales_tax_percent,ap.discount_percent, a.uid
    from account_plans ap inner join accounts a
        on ap.company_id = a.company_id and
           ap.account_uid = a.uid
    where a.company_id = $1 and ap.status='active'
    ) apo on pp.uid=apo.plan_id;
-- name: GetCustomerDatedPricingPlans :many
SELECT apo.company_id, apo.account_uid,apo.external_guid,pp.name,
       pp.status, pp.currency,pp.plan_json,apo.salesorder,
       apo.payment_terms,apo.start_date,apo.end_date,
       pp.billing_duration_months,pp.billing_cycle_months,
       apo.billing_currency,apo.sales_tax_percent, apo.discount_percent
FROM pricing_plans pp inner join
     (
         select ap.company_id, ap.account_uid, a.external_guid,
                ap.plan_id,ap.salesorder,
                ap.payment_terms,ap.start_date,ap.end_date,
                ap.billing_currency,ap.sales_tax_percent,ap.discount_percent, a.uid
         from account_plans ap inner join accounts a
                                          on ap.company_id = a.company_id and
                                             ap.account_uid = a.uid
         where a.company_id = $1 and ap.status='active'
     ) apo on pp.uid=apo.plan_id;
-- name: GetCustomerActivePricingPlan :one
SELECT apo.company_id, apo.account_uid,apo.external_guid,pp.name,apo.plan_id,apo.account_plan_uid,
       pp.status, pp.plan_type,pp.currency,pp.plan_json,apo.salesorder,
       apo.payment_terms,apo.start_date,apo.end_date,
       apo.billing_currency,apo.sales_tax_percent, apo.discount_percent,
       pp.billing_duration_months,pp.billing_cycle_months,
       pp.fixed_charge,pp.credit_rollover
FROM pricing_plans pp inner join
     (
         select ap.company_id, ap.account_uid, a.external_guid,
                ap.plan_id,ap.salesorder, ap.uid as account_plan_uid,
                ap.payment_terms,ap.start_date,ap.end_date,
                ap.billing_currency,ap.sales_tax_percent,a.uid,ap.discount_percent
         from account_plans ap inner join accounts a
           on ap.company_id = a.company_id and
             ap.account_uid = a.uid
         where a.company_id = $1 and a.uid = $2 and ap.uid = $3 and ap.status='active'
     ) apo on pp.uid=apo.plan_id;
-- name: GetCustomerPricingPlan :one
SELECT apo.company_id, apo.account_uid,apo.external_guid,pp.name,apo.plan_id,apo.account_plan_uid,
       pp.status, pp.plan_type,pp.currency,pp.plan_json,apo.salesorder,
       apo.payment_terms,apo.start_date,apo.end_date,
       apo.billing_currency,apo.sales_tax_percent, apo.discount_percent,
       pp.billing_duration_months,pp.billing_cycle_months,
       pp.fixed_charge,pp.credit_rollover
FROM pricing_plans pp inner join
     (
         select ap.company_id, ap.account_uid, a.external_guid,
                ap.plan_id,ap.salesorder, ap.uid as account_plan_uid,
                ap.payment_terms,ap.start_date,ap.end_date,
                ap.billing_currency,ap.sales_tax_percent,a.uid,ap.discount_percent
         from account_plans ap inner join accounts a
                                          on ap.company_id = a.company_id and
                                             ap.account_uid = a.uid
         where a.company_id = $1 and a.uid = $2 and ap.uid = $3
     ) apo on pp.uid=apo.plan_id;
-- name: GetCompany :one
SELECT * FROM companies where id = $1;
-- name: GetCompanyByUid :one
SELECT * FROM companies where uid = $1;
-- name: ListCompanies :many
SELECT * FROM companies order by name;
-- name: GetCustomerBillingScheduleByCompanyCustomerAccountPlan :many
SELECT * FROM customer_billing_schedules where company_id = $1 and customer_plan_id=$2;
-- name: GetDueCustomerBillingScheduleByCompany :many
SELECT bs.id, bs.uid, bs.label, bs.billing_sequence, bs.generated_bill, bs.billing_start_date,
       bs.billing_end_date,bs.customer_plan_id, bs.customer_id, bs.company_id, bs.created_by,
       bs.last_updated_by, bs.date_created, bs.date_updated, a.external_guid,bs.plan_type,
       bs.payment_transaction_info
        FROM
       customer_billing_schedules bs inner join accounts a
        on bs.customer_id=a.uid
        where bs.company_id = $1 and bs.generated_bill = false
          and (
              (bs.billing_end_date < current_timestamp and bs.plan_type not like '%prepaid%')
              or
              (bs.billing_start_date < current_timestamp and bs.plan_type like '%prepaid%')
              )
        order by bs.billing_end_date ;
-- name: GetUnreconciledPrepaidCustomerBillingScheduleByCompany :many
SELECT bs.id, bs.uid, bs.label, bs.billing_sequence, bs.generated_bill, bs.billing_start_date,
       bs.billing_end_date,bs.customer_plan_id, bs.customer_id, bs.company_id, bs.created_by,
       bs.last_updated_by, bs.date_created, bs.date_updated, a.external_guid,bs.plan_type,
       bs.last_reconciled,bs.pricing_plan_id
FROM
    customer_billing_schedules bs inner join accounts a
    on bs.customer_id=a.uid
where bs.company_id = $1 and bs.billing_start_date < current_timestamp and
      bs.plan_type like '%prepaid%' and bs.generated_bill ='t' and
      bs.fully_reconciled = 'f' and bs.last_reconciled < $2
    order by bs.billing_start_date ;
-- name: SaveCustomerBillingSchedule :exec
INSERT INTO customer_billing_schedules (label,billing_sequence,
    billing_start_date,billing_end_date,
    customer_plan_id,pricing_plan_id,customer_id,company_id,plan_type,
    created_by,last_updated_by,payment_transaction_info)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12);
-- name: SetBillGenerated :exec
UPDATE customer_billing_schedules set generated_bill = true where company_id = $1 and uid = $2;
-- name: SetBillReconciliationStatus :exec
UPDATE customer_billing_schedules set last_reconciled = $3, fully_reconciled=$4  where company_id = $1 and uid = $2;
-- name: DeleteBillingScheduleItems :exec
delete from customer_billing_schedules where company_id = $1 and uid = ANY($2::text[]);
-- name: GetCompaniesWithInvoices :many
SELECT c.*, u.email as primary_billing_user_email, u.name as primary_billing_user_name FROM companies c
    left outer join users u on c.primary_billing_user_id = u.id and c.id = u.company_id
WHERE EXISTS (SELECT b.uid FROM customer_bills b WHERE b.company_id=c.id and b.status != 'Paid');
-- name: GetInvoices :many
SELECT b.* FROM customer_bills b WHERE b.status != 'Paid' and b.company_id = $1;
-- name: GetExternalAccountId :one
SELECT * FROM account_external_ids a WHERE a.company_id = $1 and a.account_uid = $2 and a.app_name = $3;
-- name: GetInvoiceContacts :many
SELECT * FROM contacts c WHERE c.is_billing = true and c.status = 'active' and c.company_id = $1;
-- name: UpdateCustomerBillExtInvoice :exec
UPDATE customer_bills SET status=$3, external_invoice_app=$4, external_invoice_id=$5 WHERE company_id=$1 and uid=$2;
-- name: UpdateCustomerBillWorkflow :exec
UPDATE customer_bills SET status=$4, last_email_sent_at=$5 WHERE status=$1 and company_id=$2 and uid=$3;
-- name: UpdateCustomerBillPayment :exec
UPDATE customer_bills SET status=$2 WHERE external_invoice_app=$1 and external_invoice_id=$2;
-- name: GetCustomerBill :one
SELECT A.NAME, A.ADDRESS_LINE1,A.ADDRESS_LINE2,A.CITY,A.ZIP,A.STATE,A.COUNTRY,
       A.EXTERNAL_GUID,CB.ID, CB.UID, CB.STATUS,CB.BILLING_DATE, CB.DUE_DATE,
       A.INVOICE_EMAIL, CB.SERVICE_BILL,CB.BILL_NUMBER,
       CB.ACCOUNT_UID, CB.COMPANY_ID, CB.START_DATE, CB.END_DATE, CB.BILLING_PRICE_UNITS,
       CB.CREDITS_APPLIED_UNITS,CB.SUB_TOTAL_UNITS,CB.FINAL_PRICE_UNITS,CB.DATE_CREATED,CB.DATE_UPDATED ,
       CB.BILLING_CURRENCY_CODE, CB.TOTAL_DISCOUNT_UNITS, CB.TAX_UNITS,
       CB.SALES_TAX_PERCENT,CB.DISCOUNT_PERCENT, CB.BILL_PDF,CB.pricing_plan_type
FROM
    ACCOUNTS A INNER JOIN (SELECT * FROM CUSTOMER_BILLS CB0 WHERE CB0.COMPANY_ID=$1 AND CB0.UID=$2) CB ON
                A.COMPANY_ID = CB.COMPANY_ID AND A.UID = CB.ACCOUNT_UID;
-- name: UpdateCustomerBillPDFUrl :exec
UPDATE CUSTOMER_BILLS SET BILL_PDF=$2 WHERE UID=$1;
-- name: GetAllCustomersSummaryBills :many
SELECT A.NAME,A.INVOICE_EMAIL,A.EXTERNAL_GUID,CB.ID, CB.UID, CB.STATUS,CB.BILLING_DATE, CB.DUE_DATE,
       CB.ACCOUNT_UID, CB.COMPANY_ID, CB.START_DATE, CB.END_DATE, CB.BILLING_PRICE_UNITS,
       CB.CREDITS_APPLIED_UNITS,CB.SUB_TOTAL_UNITS,CB.FINAL_PRICE_UNITS,CB.DATE_CREATED,CB.DATE_UPDATED,
       CB.BILL_NUMBER,CB.BILLING_CURRENCY_CODE, CB.TOTAL_DISCOUNT_UNITS, CB.TAX_UNITS,CB.pricing_plan_type,
       CB.SERVICE_BILL,CB.pricing_plan_uid,CB.account_plan_uid
       FROM
         ACCOUNTS A INNER JOIN (SELECT * FROM CUSTOMER_BILLS  WHERE CUSTOMER_BILLS.DATE_CREATED >= $2 AND CUSTOMER_BILLS.DATE_CREATED <= $3) CB ON
       A.COMPANY_ID = CB.COMPANY_ID AND A.UID = CB.ACCOUNT_UID AND A.COMPANY_ID=$1;
-- name: GetCustomersSummaryBills :many
SELECT A.NAME, A.EXTERNAL_GUID,CB.ID, CB.UID, CB.STATUS,CB.BILLING_DATE, CB.DUE_DATE, CB.ACCOUNT_UID, CB.COMPANY_ID, CB.START_DATE, CB.END_DATE, CB.BILLING_PRICE_UNITS,
       CB.CREDITS_APPLIED_UNITS,CB.SUB_TOTAL_UNITS,CB.FINAL_PRICE_UNITS,CB.DATE_CREATED,CB.DATE_UPDATED ,
       CB.BILL_NUMBER,CB.BILLING_CURRENCY_CODE, CB.TOTAL_DISCOUNT_UNITS, CB.TAX_UNITS,CB.pricing_plan_type,
       CB.SERVICE_BILL,CB.pricing_plan_uid,CB.account_plan_uid
       FROM
        ACCOUNTS A INNER JOIN (SELECT * FROM CUSTOMER_BILLS WHERE CUSTOMER_BILLS.DATE_CREATED >= $3 AND CUSTOMER_BILLS.DATE_CREATED  <= $4) CB ON
                A.COMPANY_ID = CB.COMPANY_ID AND A.UID = CB.ACCOUNT_UID AND
                A.COMPANY_ID=$1 AND A.EXTERNAL_GUID = $2;
-- name: SaveCustomerBill :one
INSERT INTO CUSTOMER_BILLS (COMPANY_ID, ACCOUNT_UID,BILL_NUMBER,billing_schedule_id,
    START_DATE,END_DATE,BILLING_CURRENCY_CODE,CUSTOMER_NAME,STATUS,
    BILLING_PRICE_UNITS,CREDITS_APPLIED_UNITS,SUB_TOTAL_UNITS,FINAL_PRICE_UNITS,TAX_UNITS,total_discount_units,
    SERVICE_BILL,ACCOUNT_PLAN_NAME,pricing_plan_uid,account_plan_uid,
    CREATED_BY,LAST_UPDATED_BY,BILLING_EMAIL,SALES_TAX_PERCENT,DISCOUNT_PERCENT,
    DATE_CREATED,DATE_UPDATED,BILLING_DATE,DUE_DATE,PRICING_PLAN_TYPE)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21, $22,$23,$24,$25,$26,$27,$28,$29)
returning uid;
-- name: GetCustomerBillForExternalInvoiceId :one
SELECT * from customer_bills where company_id = $1 and external_invoice_app = $2 and external_invoice_id = $3;
-- name: GetCustomerBillCommunicationsInfo :one
SELECT billing_alert_email FROM ACCOUNTS WHERE COMPANY_ID = $1 AND UID = $2 AND billing_alerts = TRUE;
-- name: GetAllCustomerServiceUsageGroupedByMeter :many
select meter_group,meter_key, sum(usage_value::double precision)::double precision total_usage,
max(date_updated::timestamp) last_updated, cu.company_id company_id from customer_usages cu
    where cu.company_id = $1 and cu.start_date >= $2 and cu.end_date < $3 and  cu.meter_key = ANY($4::text[])
    group by company_id,meter_group, meter_key;
-- name: GetCustomerServiceUsageGroupedByMeter :many
select  meter_group,meter_key, sum(usage_value::double precision)::double precision total_usage,
max(date_updated::timestamp) last_updated, cu.company_id company_id from customer_usages cu
where cu.company_id = $1 and cu.external_customer_id = $2 and cu.start_date >= $3 and cu.end_date < $4 and  cu.meter_key = ANY($5::text[])
group by company_id,meter_group, meter_key;
-- name: GetCompanyUsageGroupedByCustomerAndMonth :many
select cu1.usage_month::timestamp usage_month, cu1.company_id company_id, a.name,a.uid,
       cu1.external_customer_id,cu1.meter_group,
       cu1.meter_key,
        cu1.tv::double precision usage_value,
       cu1.lu::timestamp last_updated from accounts a join
    (
    select date_trunc('month',start_date) usage_month,external_customer_id, meter_group,meter_key, sum(usage_value::double precision) tv,
    max(date_updated::timestamp) lu, cu.company_id company_id from
    customer_usages cu
    where cu.company_id = $1 group by
    company_id,usage_month,external_customer_id,meter_group, meter_key
    ) cu1 on cu1.external_customer_id=a.external_guid and cu1.company_id=a.company_id;
-- name: GetAllCustomersAllServicesUsageGroupedByCustomerAndTimeWindow :many
select cu1.window_start::timestamp window_start, cu1.company_id company_id, a.name,a.uid,
       cu1.external_customer_id,cu1.meter_group,
       cu1.meter_key,
       cu1.tv::double precision usage_value,
       cu1.lu::timestamp last_updated from accounts a join
    (
    select date_trunc($4,start_date) window_start, external_customer_id, meter_group,meter_key, sum(usage_value::double precision) tv,
    max(date_updated::timestamp) lu, cu.company_id company_id from
    customer_usages cu
    where cu.company_id = $1 and cu.start_date >= $2 and cu.end_date < $3 group by
    company_id,window_start,external_customer_id,meter_group, meter_key
    ) cu1 on cu1.external_customer_id=a.external_guid and cu1.company_id=a.company_id;
-- name: GetCustomersUsageGroupedByCustomerAndTimeWindow :many
select cu1.window_start::timestamp window_start, cu1.company_id company_id, a.name,a.uid,
       cu1.external_customer_id,cu1.meter_group,
       cu1.meter_key,
       cu1.tv::double precision usage_value,
       cu1.lu::timestamp last_updated from accounts a join
    (
    select date_trunc($5,start_date) window_start, external_customer_id, meter_group,meter_key, sum(usage_value::double precision) tv,
    max(date_updated::timestamp) lu, cu.company_id company_id from
    customer_usages cu
    where cu.company_id = $1 and cu.start_date >= $2 and cu.end_date < $3 group by
    company_id,window_start,external_customer_id,meter_group, meter_key
    ) cu1 on cu1.external_customer_id=a.external_guid and cu1.company_id=a.company_id and a.external_guid = ANY($4::text[]);
-- name: GetCustomersServiceUsageGroupedByCustomerAndTimeWindow :many
select cu1.window_start::timestamp window_start, cu1.company_id company_id, a.name,a.uid,
       cu1.external_customer_id,cu1.meter_group,
       cu1.meter_key,
       cu1.tv::double precision usage_value,
       cu1.lu::timestamp last_updated from accounts a join
    (
    select date_trunc($6,start_date) window_start,external_customer_id, meter_group,meter_key, sum(usage_value::double precision) tv,
    max(date_updated::timestamp) lu, cu.company_id company_id from
    customer_usages cu
    where cu.company_id = $1 and cu.start_date >= $2 and cu.end_date < $3 group by
    company_id,window_start,external_customer_id,meter_group, meter_key
    ) cu1 on cu1.external_customer_id=a.external_guid and cu1.company_id=a.company_id and a.external_guid = ANY($4::text[])
    and  cu1.meter_key = ANY($5::text[]);
-- name: GetAllCustomersServiceUsageGroupedByCustomerAndTimeWindow :many
select cu1.window_start::timestamp window_start, cu1.company_id company_id, a.name,a.uid,
       cu1.external_customer_id,cu1.meter_group,
       cu1.meter_key,
       cu1.tv::double precision usage_value,
       cu1.lu::timestamp last_updated from accounts a join
    (
    select date_trunc($5,start_date) window_start,external_customer_id, meter_group,meter_key, sum(usage_value::double precision) tv,
    max(date_updated::timestamp) lu, cu.company_id company_id from
    customer_usages cu
    where cu.company_id = $1 and cu.start_date >= $2 and cu.end_date < $3 group by
    company_id,window_start,external_customer_id,meter_group, meter_key
    ) cu1 on cu1.external_customer_id=a.external_guid and cu1.company_id=a.company_id
    and  cu1.meter_key = ANY($4::text[]);
-- name: GetAllCustomersCustomGranularityServiceUsageGroupedByCustomerAndTimeWindow :many
select cu1.window_start::timestamp window_start, cu1.company_id company_id, a.name,a.uid,
       cu1.external_customer_id,cu1.meter_group,
       cu1.meter_key,
       cu1.tv::double precision usage_value,
       cu1.lu::timestamp last_updated from accounts a join
    (
    select date_bin($5,start_date, TIMESTAMP '1969-01-01')  window_start,external_customer_id, meter_group,meter_key, sum(usage_value::double precision) tv,
    max(date_updated::timestamp) lu, cu.company_id company_id from
    customer_usages cu
    where cu.company_id = $1 and cu.start_date >= $2 and cu.end_date < $3 group by
    company_id,window_start,external_customer_id,meter_group, meter_key
    ) cu1 on cu1.external_customer_id=a.external_guid and cu1.company_id=a.company_id
    and  cu1.meter_key = ANY($4::text[]);
-- name: GetCustomersCustomGranularityUsageGroupedByCustomerAndTimeWindow :many
select cu1.window_start::timestamp window_start, cu1.company_id company_id, a.name,a.uid,
       cu1.external_customer_id,cu1.meter_group,
       cu1.meter_key,
       cu1.tv::double precision usage_value,
       cu1.lu::timestamp last_updated from accounts a join
    (
    select date_bin($5,start_date, TIMESTAMP '1969-01-01') window_start, external_customer_id, meter_group,meter_key, sum(usage_value::double precision) tv,
    max(date_updated::timestamp) lu, cu.company_id company_id from
    customer_usages cu
    where cu.company_id = $1 and cu.start_date >= $2 and cu.end_date < $3 group by
    company_id,window_start,external_customer_id,meter_group, meter_key
    ) cu1 on cu1.external_customer_id=a.external_guid and cu1.company_id=a.company_id and a.external_guid = ANY($4::text[]);
-- name: GetCustomersCustomGranularityServiceUsageGroupedByCustomerAndTimeWindow :many
select cu1.window_start::timestamp window_start, cu1.company_id company_id, a.name,a.uid,
       cu1.external_customer_id,cu1.meter_group,
       cu1.meter_key,
       cu1.tv::double precision usage_value,
       cu1.lu::timestamp last_updated from accounts a join
    (
    select date_bin($6,start_date, TIMESTAMP '1969-01-01') window_start,external_customer_id, meter_group,meter_key, sum(usage_value::double precision) tv,
    max(date_updated::timestamp) lu, cu.company_id company_id from
    customer_usages cu
    where cu.company_id = $1 and cu.start_date >= $2 and cu.end_date < $3 group by
    company_id,window_start,external_customer_id,meter_group, meter_key
    ) cu1 on cu1.external_customer_id=a.external_guid and cu1.company_id=a.company_id and a.external_guid = ANY($4::text[])
    and  cu1.meter_key = ANY($5::text[]);
-- name: GetAllCustomersCustomGranularityAllServicesUsageGroupedByCustomerAndTimeWindow :many
select cu1.window_start::timestamp window_start, cu1.company_id company_id, a.name,a.uid,
       cu1.external_customer_id,cu1.meter_group,
       cu1.meter_key,
       cu1.tv::double precision usage_value,
       cu1.lu::timestamp last_updated from accounts a join
    (
    select date_bin($4,start_date, TIMESTAMP '1969-01-01') window_start, external_customer_id, meter_group,meter_key, sum(usage_value::double precision) tv,
    max(date_updated::timestamp) lu, cu.company_id company_id from
    customer_usages cu
    where cu.company_id = $1 and cu.start_date >= $2 and cu.end_date < $3 group by
    company_id,window_start,external_customer_id,meter_group, meter_key
    ) cu1 on cu1.external_customer_id=a.external_guid and cu1.company_id=a.company_id;
-- name: GetTopCustomerAndServices :many
select external_customer_id, meter_key,sum(usage_value) usages from customer_usages
 where company_id=$1 group by external_customer_id,meter_key  order by usages desc limit 50;
-- name: GetTopCustomerForServices :many
select external_customer_id, meter_key,sum(usage_value) usages from customer_usages
where company_id=$1 and meter_key = ANY($2::text[]) group by external_customer_id,meter_key  order by usages desc limit 50;
-- name: GetCustomerUsageGroupedByMeter :many
select cu1.usage_month::timestamp usage_month, cu1.company_id company_id, a.name,a.uid,
       cu1.external_customer_id,cu1.meter_group,
       cu1.meter_key,
        cu1.tv::double precision usage_value,
       cu1.lu::timestamp last_updated from accounts a join
    (
    select date_trunc('month',start_date) usage_month, external_customer_id, meter_group,meter_key, sum(usage_value::double precision) tv,
    max(date_updated::timestamp) lu, cu.company_id company_id from
    customer_usages cu
    where cu.company_id = $1 and cu.external_customer_id = $2 and cu.start_date >= $3 and cu.end_date < $4 group by
    company_id,usage_month,external_customer_id,meter_group, meter_key
    ) cu1 on cu1.external_customer_id=a.external_guid and cu1.company_id=a.company_id;

-- name: GetCustomerMeterUsage :one
select sum(usage_value::double precision)::double precision usage_value from customer_usages where
      company_id = $1 and external_customer_id = $2 and meter_key = $3 and
      start_date >= $4 and end_date < $5;
-- name: DeleteCustomerUsages :exec
DELETE from CUSTOMER_USAGES where company_id=$1 and start_date>=$2 and end_date<$3 and meter_key = $4;
-- name: UpsertCustomerUsages :exec
INSERT INTO CUSTOMER_USAGES(external_customer_id,company_id,
                            meter_group, meter_key,
                            usage_value,usage_price,
                            group_by,group_by_key_ordered,
                            start_date, end_date,
                            created_by, last_updated_by,
                            date_created, date_updated)
values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14);
-- name: GetGroupedCurrentMonthMeterUsagesByCustomer :many
SELECT group_by, sum(usage_value)::double precision total FROM customer_usages_current_month_by_day WHERE
       COMPANY_ID=$1 AND EXTERNAL_CUSTOMER_ID=$2 AND
       METER_KEY=$3 AND USAGE_TIME>=$4 AND USAGE_TIME<$5 group by group_by;
-- name: GetGroupedPreviousMonthMeterUsagesByCustomer :many
SELECT group_by, sum(usage_value)::double precision total FROM customer_usages_previous_month_by_day WHERE
        COMPANY_ID=$1 AND EXTERNAL_CUSTOMER_ID=$2 AND
        METER_KEY=$3 AND USAGE_TIME>=$4 AND USAGE_TIME<$5 group by group_by;
-- name: GetGroupedPrePreviousTwoMonthsMeterUsagesByCustomer :many
SELECT group_by, sum(usage_value)::double precision total FROM customer_usages_pre_previous_two_months_by_day WHERE
    COMPANY_ID=$1 AND EXTERNAL_CUSTOMER_ID=$2 AND
    METER_KEY=$3 AND USAGE_TIME>=$4 AND USAGE_TIME<$5 group by group_by;
-- name: GetAllServicesByCompany :many
select * from services where company_id=$1;

-- name: GetAllServiceMetersByCompany :many
select m.uid, ms.service_uid, m.meter_key, m.meter_group, ms.name, m.status, m.group_by, m.aggregation, m.aggregate_on
from meter_services ms left outer join meters m on ms.company_id = m.company_id and ms.meter_uid = m.uid
where ms.company_id=$1;
-- name: ListActiveServiceMeters :many
select m.uid, ms.service_uid, m.meter_key, m.meter_group, ms.name, m.status, m.group_by, m.aggregation, m.aggregate_on
from meter_services ms left outer join meters m on ms.company_id = m.company_id and ms.meter_uid = m.uid
where ms.company_id=$1;
-- name: ListServiceMetersByCompanyAndMeterGroup :many
select m.uid, ms.service_uid, m.meter_key, m.meter_group, ms.name, m.status, m.group_by, m.aggregation, m.aggregate_on
from meter_services ms left outer join meters m on ms.company_id = m.company_id and ms.meter_uid = m.uid
where ms.company_id=$1 and m.meter_group=$2;

-- name: GetAllMetersByCompany :many
select * from meters where company_id=$1;
-- name: ListActiveMetersByCompany :many
select * from meters where company_id=$1 and status='active';
-- name: ListMetersByCompanyAndMeterGroup :many
select * from meters where company_id=$1 and meter_group=$2;
-- name: AddMeter :exec
INSERT INTO meters (company_id,meter_key,meter_group,aggregation,aggregate_on,group_by,is_otlp)
VALUES ($1,$2,$3,$4,$5,$6,$7)
ON CONFLICT ON CONSTRAINT uq_new_meter_key DO NOTHING;

-- name: GetMetricAndPricingUnitOfMeasurements :many
select uom_type, symbol,ratio::bigint,uom_for from unit_of_measures a inner join
    (select 'meter' as uom_for , uom as uom_id from meters where company_id = $1 and meter_key=$2
        union
     select 'price' as uom_for, $3::uuid as uom_id
     ) b on a.uid=b.uom_id  ;
-- name: GetAllMeterServicesByCompany :many
select * from meter_services where company_id=$1;

-- name: GetCreditRecord :one
SELECT * from credit_ledgers where company_id=$1 and uid=$2;

-- name: InsertCredit :exec
INSERT into credit_ledgers
    (account_uid,credit_amount,credit_bought,credit_type_id,credit_name,credit_restriction_object,
     company_id,created_by,last_updated_by,start_date ,end_date,restriction)
    VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12);
-- name: GetLockedApplicableCreditsByCustomer :many
SELECT id,account_uid,credit_name,
       credit_amount, credit_bought,credit_used,credit_used_map,
       reconcile_hold,reconcile_map,date_updated
    FROM credit_ledgers WHERE
    COMPANY_ID=$1 AND ACCOUNT_UID=$2 AND (CREDIT_AMOUNT + RECONCILE_HOLD)> 0 AND
    restriction = 'f' and
    START_DATE <= now() AND END_DATE >= now() order by id for update ;

-- name: GetTotalBoughtCreditsByExternalCustomerID :one
SELECT sum(cl.credit_bought) FROM credit_ledgers cl inner join accounts a on
        a.uid=cl.account_uid
WHERE
        cl.COMPANY_ID=$1 AND a.external_guid=$2 AND cl.CREDIT_bought > 0;
-- name: GetTotalAvailableCreditsByExternalCustomerID :one
SELECT sum(cl.credit_amount) FROM credit_ledgers cl inner join accounts a on
        a.uid=cl.account_uid
        WHERE
        cl.COMPANY_ID=$1 AND a.external_guid=$2 AND cl.CREDIT_AMOUNT > 0 AND
        cl.START_DATE <= now() AND cl.END_DATE >= now();
-- name: GetCreditRecordsByExternalCustomerID :many
SELECT * FROM credit_ledgers cl inner join accounts a on
        a.uid=cl.account_uid
WHERE
        cl.COMPANY_ID=$1 AND a.external_guid=$2 ;

-- name: UpdateCustomerCredits :exec
UPDATE credit_ledgers SET CREDIT_AMOUNT=$3, credit_used = $4,
        reconcile_hold = $5,reconcile_map = $6,credit_used_map = $7,
        date_updated = $8
    WHERE company_id= $1 and ID=$2 and (credit_amount + reconcile_hold)>0;
-- name: UpdateCustomerCreditsAndRestriction :exec
UPDATE credit_ledgers SET CREDIT_AMOUNT=$4, CREDIT_USED = $5 , restriction=$6 , date_updated = $7 WHERE
    company_id=$1  and account_uid = $2 and credit_restriction_object=$3 and credit_amount>0;
-- name: GetAPIKeyDetail :one
SELECT * FROM API_KEYS where key_hash=$1;
-- name: GetCompanyAPIKeys :many
SELECT * FROM API_KEYS where company_id=$1;
-- name: UpdateApiKeyStatus :exec
UPDATE API_KEYS SET STATUS=$3 WHERE COMPANY_ID=$1 and UID=$2;
-- name: DeleteApiKey :exec
DELETE FROM API_KEYS WHERE COMPANY_ID=$1 and UID=$2;
-- name: SaveApiKey :exec
INSERT INTO API_KEYS (COMPANY_ID, NAME,KEY_HASH,IAM_POLICY,DATE_CREATED,EXPIRES_ON, STATUS)
VALUES ($1,$2,$3,$4,$5,$6,$7);
-- name: GetActiveIntegrations :many
select cca.id connected_app_id,cca.uid connected_app_uid,
       c.id company_id, c.uid company_uid,
       cca.app_name app_name, cca.app_account_name app_account_name,
       cca.app_account_id app_account_id,
       cca.mapping as mapping,
       cca.active active,cca.date_connected date_connected,
       cca.account_sync account_sync, cca.product_sync product_sync,
       cca.send_invoice send_invoice, cca.payment_sync payment_sync,
       cca.review_before_charge review_before_charge,
       cca.send_charge_freq send_charge_freq, cca.import_data_freq import_data_freq,
       cca.last_data_synced last_data_synced, cca.last_charges_sent last_charges_sent
       from company_connected_apps cca
       join companies c on c.id=cca.company_id
       where cca.active = true;
-- name: GetActiveIntegrationsByCompanyAndPartner :many
select cca.id connected_app_id,cca.uid connected_app_uid,
       c.id company_id, c.uid company_uid,
       cca.app_name app_name, cca.app_account_name app_account_name,
       cca.app_account_id app_account_id,
       cca.mapping as mapping,
       cca.active active,cca.date_connected date_connected,
       cca.account_sync account_sync, cca.product_sync product_sync,
       cca.send_invoice send_invoice, cca.payment_sync payment_sync,
       cca.review_before_charge review_before_charge,
       cca.send_charge_freq send_charge_freq, cca.import_data_freq import_data_freq,
       cca.last_data_synced last_data_synced, cca.last_charges_sent last_charges_sent
from company_connected_apps cca
         join companies c on c.id=cca.company_id
where cca.company_id=$1 and cca.app_name=$2 and cca.active = true;
-- name: SetIntegrationDataLastSynced :exec
update company_connected_apps set last_data_synced = $3 where company_id=$1 and uid=$2;
-- name: SetIntegrationAccountsLastMerged :exec
update company_connected_apps set last_accounts_merged = $2 where company_id=$1;
-- name: GetCompanyConnectedApp :one
SELECT * from company_connected_apps where company_id = $1 and app_name = $2;
-- name: GetCompanyConnectedAppByUid :one
SELECT a.* from company_connected_apps a
    join companies c on a.company_id = c.id
    where c.uid = $1 and a.app_name = $2;
-- name: SetAppData :exec
UPDATE company_connected_apps
SET app_data = jsonb_set(app_data, $3, $4, true)
WHERE company_id = $1 and app_name = $2;
-- name: GetConnectedInvoiceApps :many
select * from company_connected_apps cca where cca.send_invoice = true and cca.active = true and cca.company_id = $1;
-- name: UpsertIntegrationPartnerStagingCustomers :exec
insert into integration_partner_accounts_staging
    (
        name,external_guid,url,phone,address_line1,address_line2,address_line3,country,city,state,zip,
        invoice_email,overage_alert_email,billing_alert_email,company_id,partner_customer_id,app_name,
        date_created,date_updated
     )
values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)
on conflict("app_name","company_id","partner_customer_id") do
update set (name,external_guid,url,phone,address_line1,address_line2,address_line3,country,city,state,zip,
    invoice_email,overage_alert_email,billing_alert_email,date_updated) = ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$19) ;
-- name: IntegrationAccountsMerge :exec
call merge_accounts($1);
-- name: UpsertIntegrationPartnerStagingIds :exec
insert into account_external_ids_staging
(
    company_id,external_id,app_name,partner_customer_id,
    date_created,date_updated
)
values ($1,$2,$3,$4,$5,$6)
    on conflict do nothing;
-- name: UpsertIntegrationPartnerIds :exec
insert into account_external_ids
(
    company_id,account_uid,app_name,source_account_uuid
)
values ($1,$2,$3,$4)
on conflict do nothing;
-- name: IntegrationAccountsIdMerge :exec
call merge_account_ids($1);
-- name: UpsertIntegrationStagingCharges :exec
insert into integration_charges_staging
(
    app_name,company_id,transaction_id,transaction_date,
    amount,amount_captured,amount_refunded,currency,
    invoice_id,customer_id,date_created
)
values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
    on conflict do nothing;
-- name: InsertPaymentMethod :exec
insert into account_payment_methods
(company_id,account_uid,external_account_id,name,type,payment_methods_app,payment_app_customer_id,payment_app_method_id,created_by,last_updated_by)
values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10);

-- name: InsertPayment :exec
insert into payments
(
    company_id,account_uid,invoice_uid,payment_app,payment_app_record_id,payment_app_customer_id,payment_method_uid,transaction_id,transaction_date,payment_amount,payment_status,created_by,last_updated_by,date_created,date_updated
)
values ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
ON CONFLICT(company_id, payment_method_uid, transaction_id) DO NOTHING;
-- name: IntegrationPaymentsMerge :exec
call process_external_payment($1);
-- name: GetCompanyPaymentMethod :one
SELECT * from company_payment_methods where company_id = $1 and payment_method = $2;
-- name: GetAllUnitOfMeasures :many
SELECT * from unit_of_measures;
