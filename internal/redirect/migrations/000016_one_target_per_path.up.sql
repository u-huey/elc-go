SET LOCAL lock_timeout = '3s';

CREATE FUNCTION elc_route_key(path TEXT) RETURNS TEXT LANGUAGE plpgsql IMMUTABLE STRICT AS $$
DECLARE
    decoded TEXT := '';
    part    TEXT;
BEGIN
    IF path !~ '%[0-9A-Fa-f]{2}' THEN
        decoded := path;
    ELSE
        FOR part IN
            SELECT m[1] FROM regexp_matches(path, '(%2[Ff]|(?:%(?!2[Ff])[0-9A-Fa-f]{2})+|[^%]+|%)', 'g') AS m
        LOOP
            IF part ~* '^%2f$' THEN
                part := '%2F';
            ELSIF part ~ '^%[0-9A-Fa-f]{2}' THEN
                BEGIN
                    part := convert_from(decode(replace(part, '%', ''), 'hex'), 'UTF8');
                EXCEPTION WHEN character_not_in_repertoire OR untranslatable_character THEN
                    NULL;
                END;
            END IF;
            decoded := decoded || part;
        END LOOP;
    END IF;
    RETURN COALESCE(NULLIF(rtrim(normalize(decoded, NFC), '/'), ''), '/');
END;
$$;

CREATE FUNCTION elc_route_target_key(target TEXT) RETURNS TEXT LANGUAGE sql IMMUTABLE STRICT AS $$
    SELECT CASE WHEN target ~* '^https?://' THEN target
        ELSE elc_route_key(substring(target FROM '^[^?#]*')) || substring(target FROM '^[^?#]*(.*)$') END
$$;

CREATE INDEX idx_redirects_route_key ON redirects (elc_route_key(from_path)) WHERE is_active;

CREATE FUNCTION elc_redirect_one_target() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    key   TEXT := elc_route_key(NEW.from_path);
    found TEXT;
BEGIN
    PERFORM pg_advisory_xact_lock(hashtext('elc_redirect_key'), hashtext(key));
    SELECT string_agg(DISTINCT to_path, ', ') INTO found
    FROM redirects
    WHERE is_active AND elc_route_key(from_path) = key
    HAVING count(DISTINCT elc_route_target_key(to_path)) > 1;
    IF found IS NOT NULL THEN
        RAISE EXCEPTION 'Đường dẫn % đang có nhiều chuyển hướng tới các đích khác nhau (%), do nguồn được lưu ở nhiều cách viết trông giống nhau. Sửa về cùng một đích, hoặc xoá bớt dòng.', key, found
            USING ERRCODE = 'unique_violation';
    END IF;
    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER trg_redirect_one_target
    AFTER INSERT OR UPDATE OF from_path, to_path, is_active ON redirects
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW WHEN (NEW.is_active) EXECUTE FUNCTION elc_redirect_one_target();
