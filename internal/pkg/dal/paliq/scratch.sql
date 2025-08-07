select cu.company_id company_id, a.name,a.uid,
       cu.external_customer_id,cu.meter_group,
       cu.meter_key, cu.usage_time::timestamp,
       cu.tv::double precision tv,
       cu.tp::double precision tp,
       cu.lu from accounts a join
    (
            select external_customer_id, meter_group,meter_key, sum(usage_value::double precision) tv,
                 max(view_refreshed_at::timestamp) lu, cu.company_id company_id from
                 customer_usages cu
            where cu.company_id = $1 and cu.start_date >= $2 and cu.end_date < $3 group by
             company_id,external_customer_id,meter_group, meter_key
    ) cu on cu.external_customer_id=a.external_guid and cu.company_id=a.company_id