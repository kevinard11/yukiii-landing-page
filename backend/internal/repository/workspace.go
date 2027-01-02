package repository

import (
	"context"

	"example.com/starter/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Satu query untuk metadata lintas fitur. Kata kunci kosong hanya dipakai dashboard.
// Setiap cabang membatasi hasil sebelum digabung agar satu fitur tidak memenuhi panel.
func workspaceItems(ctx context.Context, db *pgxpool.Pool, uid int64, query string) ([]models.WorkspaceItem, error) {
	scope := models.RequestAccessScope(ctx)
	rows, err := db.Query(ctx, `
 WITH settings AS (SELECT lower($2::text) AS q, (now() AT TIME ZONE 'Asia/Jakarta')::date AS today)
 (SELECT 'calendar' AS feature,event_id AS id,title,location AS detail,0::bigint AS position,to_json(starts_at)#>>'{}' AS moment
 FROM calendar_events,settings WHERE 'calendar'=ANY($3::text[]) AND user_id=$1 AND NOT is_deleted
 AND q<>'' AND strpos(lower(concat_ws(' ',title,location,description,array_to_string(tags,' '))),q)>0
 ORDER BY (ends_at<now()), starts_at LIMIT 5)
 UNION ALL
 (SELECT 'documents',id,title,coalesce(nullif(state#>>'{fields,number}',''),state->>'kind','Draft'),0,to_json(CASE WHEN q='' THEN created_at ELSE updated_at END)#>>'{}'
 FROM document_drafts,settings WHERE 'documents'=ANY($3) AND owner_id=$1 AND NOT is_deleted
 AND (q='' OR strpos(lower(concat_ws(' ',title,state->>'kind',state#>>'{fields,number}',state#>>'{fields,subject}',state#>>'{fields,place}')),q)>0)
 ORDER BY CASE WHEN q='' THEN created_at ELSE updated_at END DESC,id DESC LIMIT 5)
 UNION ALL
 (SELECT 'trips',id,plan->>'title',coalesce(plan->>'destination',''),0,coalesce(plan->>'start','')
 FROM itineraries,settings WHERE 'trips'=ANY($3) AND user_id=$1 AND NOT is_deleted AND q<>''
 AND strpos(lower(concat_ws(' ',plan->>'title',plan->>'destination')),q)>0 ORDER BY id DESC LIMIT 5)
 UNION ALL
 (SELECT 'activities',id,a->>'title',plan->>'title',idx,concat_ws(' ',a->>'date',a->>'clock')
 FROM itineraries,settings,jsonb_array_elements(plan->'items') WITH ORDINALITY AS entries(a,idx)
 WHERE 'trips'=ANY($3) AND user_id=$1 AND NOT is_deleted
 AND (q<>'' OR (plan->>'end'>=today::text AND plan->>'start'<=(today+6)::text))
 AND CASE WHEN q='' THEN a->>'date' BETWEEN today::text AND (today+6)::text
 AND (a->>'date'>today::text OR coalesce(a->>'clock','')=''
      OR a->>'clock'>=to_char(now() AT TIME ZONE 'Asia/Jakarta','HH24:MI'))
 AND a->>'done'='false' AND coalesce(a->>'pause','')=''
 ELSE strpos(lower(concat_ws(' ',a->>'title',a->>'place',a->>'transport',a->>'note')),q)>0 END
 ORDER BY a->>'date',a->>'clock',idx LIMIT 5)
 UNION ALL
 (SELECT 'resolutions',year,g->>'title',concat_ws(' ',concat(g->>'done',' / ',g->>'target'),g->>'unit'),idx,''
 FROM annual_resolutions,settings,jsonb_array_elements(goals) WITH ORDINALITY AS goals_list(g,idx)
 WHERE 'resolutions'=ANY($3) AND user_id=$1 AND CASE WHEN q='' THEN year=extract(year FROM today)
 AND ((g->>'target')::numeric-(g->>'done')::numeric)*((g->>'target')::numeric-coalesce((g->>'start')::numeric,0))>0
 ELSE strpos(lower(concat_ws(' ',g->>'title',g->>'unit',year)),q)>0 END
 ORDER BY year DESC,idx LIMIT 5)
 UNION ALL
 (SELECT 'snippets',snippet_id,title,language,0,''
 FROM snippets,settings WHERE 'snippets'=ANY($3) AND q<>'' AND NOT is_deleted
 AND (user_id=$1 OR (visibility='shared' AND (user_id IS NULL OR $4)))
 AND strpos(lower(concat_ws(' ',title,description,language,array_to_string(tags,' '))),q)>0
 ORDER BY updated_at DESC LIMIT 5)
 UNION ALL
 (SELECT 'todos',todo_id,title,status::text,0,'' FROM todos,settings
 WHERE q<>'' AND 'todos'=ANY($3) AND NOT ('pages'=ANY($3)) AND user_id=$1 AND NOT is_deleted
 AND strpos(lower(concat_ws(' ',title,description)),q)>0 ORDER BY title LIMIT 10)
 UNION ALL
 (SELECT 'pages',page_id,title,'Pages',0,'' FROM pages,settings
 WHERE q<>'' AND 'pages'=ANY($3) AND NOT ('todos'=ANY($3)) AND user_id=$1 AND NOT is_deleted
 AND strpos(lower(title),q)>0 ORDER BY title LIMIT 10)
 `, uid, query, scope.WorkspaceRead, canReadSharedSnippets(ctx))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[models.WorkspaceItem])
}
