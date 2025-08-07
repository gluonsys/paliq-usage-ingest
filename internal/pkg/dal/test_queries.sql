Active plans query:

select cu1.usage_month::timestamp usage_month, cu1.company_id company_id, a.name,a.uid,
       cu1.external_customer_id,cu1.meter_group,cu1.meter_key,cu1.tv::double precision usage_value,
       cu1.lu::timestamp last_updated from accounts a join
    ( select date_trunc('month',start_date) usage_month,external_customer_id, meter_group,meter_key, sum(usage_value::double precision) tv,
    max(date_updated::timestamp) lu, cu.company_id company_id from  customer_usages cu
    where cu.company_id = 1 group by company_id,usage_month,external_customer_id,meter_group, meter_key
    ) cu1 on cu1.external_customer_id=a.external_guid and cu1.company_id=a.company_id;




