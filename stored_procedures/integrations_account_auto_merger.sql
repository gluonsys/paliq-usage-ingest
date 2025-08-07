CREATE PROCEDURE integrations_account_auto_merge(in_company_id bigint, requested_at timestamp with time zone)
LANGUAGE SQL
AS $$
declare
    -- existing company accounts count
    company_accounts_count integer := 0;
    company_accounts_partner_count integer := 0
    -- non scrollable cursor bound to the company's accounts in staging that were updated within the past 2 days
    --  from the requested at timestamp.
    cur_staging_accounts no scroll cursor (c_in_company_id bigint, c_requested_at timestamp with time zone) for
    select * from integration_partner_accounts_staging into selected_staging_accounts where
    company_id = c_in_company_id and
    date_updated > c_requested_at - interval '2 day' and
    date_updated <= c_requested_at;

begin
    -- get existing accounts count, and partner account count for the company
    select count(*) from accounts into company_accounts_count where company_id=in_company_id;
    select count(unique(app_name)) from integration_partner_accounts_staging into company_accounts_partner_count where company_id=in_company_id;
    if company_accounts_count > 0 or company_accounts_partner_count > 1 then
        -- if there already exist records in company accounts, or if there are more than one accounts partners,
        -- it needs a merge which is to be added later.
        raise notice 'Merge not yet implemented. Company has % accounts, and % account partners',
        company_accounts_count, company_accounts_partner_count;
    else
        -- else just copy over the records from the staging table into the accounts table for the company.
        insert into accounts
                  (name,url,external_guid,
                   phone,address_line1,address_line2,address_line3,country,city,state,zip,
                   invoice_email,overage_alert_email,billing_alert_email,
                   account_channel,created_by,last_updated_by,company_id)
            select name,url,external_guid,
                   phone,address_line1,address_line2,address_line3,country,city,state,zip,
                   invoice_email,overage_alert_email,billing_alert_email,
                   account_channel,created_by,last_updated_by,company_id
                from integration_partner_accounts_staging
            where
                company_id = c_in_company_id and
                date_updated > c_requested_at - interval '2 day' and
                date_updated <= c_requested_at;
    end if;
$$;