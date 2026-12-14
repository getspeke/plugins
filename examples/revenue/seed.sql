-- Only for the disposable database created by demo.sh.
CREATE TABLE public.ledger (
  paid_on date NOT NULL,
  plan text NOT NULL CHECK (plan IN ('Starter', 'Pro')),
  cents integer NOT NULL CHECK (cents > 0),
  settled boolean NOT NULL
);
WITH days AS (
  SELECT (now() AT TIME ZONE 'UTC')::date - i AS day, i
  FROM generate_series(-1, 30) AS i
)
INSERT INTO public.ledger
SELECT day, plan, amount, settled
FROM days CROSS JOIN LATERAL (VALUES
  ('Starter', 1500, true),
  ('Pro', 4500 + i * 100, true),
  ('Pro', 100000, false)
) AS entries(plan, amount, settled);
\getenv reader_password READER_PASSWORD
CREATE ROLE revenue_reader LOGIN PASSWORD :'reader_password';
ALTER ROLE revenue_reader SET default_transaction_read_only = on;
GRANT USAGE ON SCHEMA public TO revenue_reader;
GRANT SELECT ON public.ledger TO revenue_reader;
