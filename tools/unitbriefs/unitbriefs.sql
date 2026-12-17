-- One-time, read-only check (not part of the product): unit items whose body is not the whole brief their planning
-- turn reported. Before the unit brief change, a flow kept every unit's brief in a shared 5 KB budget and the unit
-- item got the cut brief ending in "(the whole plan: apa item show <turn>)"; a flow planned before the upgrade starts
-- its remaining units with an empty body. The planning turn's result (spec.result.units) still has every brief whole.
--
-- A unit's planning turn is the latest flow_turn child of its parent flow, created no later than the unit item, whose
-- result lists the unit's id. Units of subflow steps (body = the flow's body) have none and are not listed.
--
-- List (read-only on the live ledger; nothing is written):
--   sqlite3 -readonly -json <data dir>/ledger.db < tools/unitbriefs/unitbriefs.sql > unitbriefs.json
--   jq -r '.[] | [.unit_item, .phase, .flow, .unit, .plan_turn, .body_chars, .brief_chars] | @tsv' unitbriefs.json
--
-- Restore (only after the owner has reviewed the list; one item.update per unit item, recorded as usual):
--   jq -c '.[]' unitbriefs.json | while read -r row; do
--     apa item update "$(jq -r .unit_item <<<"$row")" --body "$(jq -r .brief <<<"$row")" \
--       --reason "restore the whole unit brief from planning turn $(jq -r .plan_turn <<<"$row")"
--   done
WITH units AS (
	SELECT u.id, u.phase, u.created_at,
		json_extract(u.data, '$.spec.flow.parent_flow') AS flow,
		json_extract(u.data, '$.spec.flow.unit') AS unit,
		coalesce(json_extract(u.data, '$.body'), '') AS body
	FROM items u
	WHERE json_extract(u.data, '$.spec.flow.origin') = 'unit'
), plans AS (
	SELECT x.id AS item, t.id AS turn, trim(coalesce(json_extract(pu.value, '$.brief'), '')) AS brief,
		row_number() OVER (PARTITION BY x.id ORDER BY t.created_at DESC, t.id DESC) AS n
	FROM units x
	JOIN item_relations r ON r.type = 'parent' AND r.to_id = x.flow
	JOIN items t ON t.id = r.from_id AND t.kind = 'flow_turn' AND t.created_at <= x.created_at
	JOIN json_each(t.data, '$.spec.result.units') pu ON json_extract(pu.value, '$.id') = x.unit
)
SELECT x.id AS unit_item, x.phase, x.flow, x.unit, p.turn AS plan_turn,
	length(trim(x.body)) AS body_chars, length(p.brief) AS brief_chars, p.brief
FROM units x
JOIN plans p ON p.item = x.id AND p.n = 1
WHERE p.brief <> '' AND trim(x.body) <> p.brief
ORDER BY x.created_at, x.id;
