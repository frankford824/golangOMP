-- Published defaults are projected from the versioned template. Draft edits stay private.
ALTER TABLE oa_office_templates
  ADD COLUMN default_l1_category VARCHAR(64) GENERATED ALWAYS AS
    (NULLIF(JSON_UNQUOTE(JSON_EXTRACT(published,'$.default_l1_category')),'')) VIRTUAL,
  ADD COLUMN default_l2_category VARCHAR(64) GENERATED ALWAYS AS
    (NULLIF(JSON_UNQUOTE(JSON_EXTRACT(published,'$.default_l2_category')),'')) VIRTUAL;
