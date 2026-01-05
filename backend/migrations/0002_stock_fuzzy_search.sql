DROP FUNCTION IF EXISTS fuzzy_find_stock;
DROP FUNCTION IF EXISTS multi_word_distance;

CREATE FUNCTION multi_word_distance(source STRING, target STRING) RETURNS INT STABLE
LANGUAGE SQL AS $$
  SELECT
    MIN(levenshtein(source, lower(word), 1, 20, 20) + (row_number) * 5)
   FROM 
    (SELECT ROW_NUMBER() OVER(), *
     FROM (SELECT trim(unnest(string_to_array(target, ' '))) AS word))
$$;

CREATE FUNCTION fuzzy_find_stock(search STRING, ticker STRING, company STRING) RETURNS INT STABLE
LANGUAGE SQL AS $$
  SELECT MIN(distances)
  FROM (SELECT
      unnest(ARRAY(
        levenshtein(search, lower(ticker), 1, 10, 10) * 7,
        multi_word_distance(search, company)
      )) AS distances)
$$;
