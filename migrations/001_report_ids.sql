BEGIN;

CREATE TABLE IF NOT EXISTS reports (
    report_id bigint PRIMARY KEY,
    report_info text NOT NULL,
    creation_time timestamptz NOT NULL,
    model_id bigint NOT NULL
);

LOCK TABLE reports IN ACCESS EXCLUSIVE MODE;

CREATE SEQUENCE IF NOT EXISTS reports_report_id_seq;
ALTER SEQUENCE reports_report_id_seq OWNED BY reports.report_id;

SELECT setval(
    'reports_report_id_seq',
    GREATEST(
        COALESCE((SELECT MAX(report_id) FROM reports), 0),
        (SELECT last_value FROM reports_report_id_seq)
    ),
    EXISTS (SELECT 1 FROM reports)
        OR (SELECT is_called FROM reports_report_id_seq)
);

ALTER TABLE reports
    ALTER COLUMN report_id SET DEFAULT nextval('reports_report_id_seq');

COMMIT;
