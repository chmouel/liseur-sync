package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/chmouel/liseur-sync/internal/store"
)

// bookColumns is the full projection of a catalog book. Every read of a
// book goes through it and through scanCatalogBook, so a column added to
// the table is added in exactly one place.
const bookColumns = `b.id, b.folder_id, b.status,
	b.relative_path, b.size_bytes, b.mtime, b.content_sha256, b.partial_md5,
	b.original_filename, b.media_type, b.calibre_id,
	b.cover_relative_path, b.cover_sha256,
	b.title, b.subtitle, b.description, b.publisher, b.published_date,
	b.created_at, b.updated_at, b.seen_at, b.absent_at`

func scanCatalogBook(row interface{ Scan(...any) error }) (store.CatalogBook, error) {
	var (
		b                store.CatalogBook
		status           string
		mtime            string
		calibreID        sql.NullInt64
		coverPath        sql.NullString
		coverSHA         sql.NullString
		createdAt, upAt  string
		seenAt, absentAt sql.NullString
	)
	if err := row.Scan(
		&b.ID, &b.FolderID, &status,
		&b.RelativePath, &b.SizeBytes, &mtime, &b.ContentSHA256, &b.PartialMD5,
		&b.OriginalFilename, &b.MediaType, &calibreID,
		&coverPath, &coverSHA,
		&b.Title, &b.Subtitle, &b.Description, &b.Publisher, &b.PublishedDate,
		&createdAt, &upAt, &seenAt, &absentAt,
	); err != nil {
		return store.CatalogBook{}, err
	}
	b.Status = store.BookStatus(status)
	if calibreID.Valid {
		id := calibreID.Int64
		b.CalibreID = &id
	}
	if coverPath.Valid {
		p := coverPath.String
		b.CoverRelativePath = &p
	}
	b.CoverSHA256 = coverSHA.String

	var err error
	if b.MTime, err = parseTime(mtime); err != nil {
		return store.CatalogBook{}, err
	}
	if b.CreatedAt, err = parseTime(createdAt); err != nil {
		return store.CatalogBook{}, err
	}
	if b.UpdatedAt, err = parseTime(upAt); err != nil {
		return store.CatalogBook{}, err
	}
	if b.SeenAt, err = parseTimePtr(seenAt); err != nil {
		return store.CatalogBook{}, err
	}
	if b.AbsentAt, err = parseTimePtr(absentAt); err != nil {
		return store.CatalogBook{}, err
	}
	return b, nil
}

func (s *Store) CatalogBookByID(ctx context.Context, viewerID, bookID string) (store.CatalogBook, error) {
	query := `SELECT ` + bookColumns + ` FROM books b WHERE b.id = ?`
	args := []any{bookID}
	if viewerID != "" {
		query += ` AND EXISTS (SELECT 1 FROM user_folders uf
			WHERE uf.folder_id = b.folder_id AND uf.user_id = ?)`
		args = append(args, viewerID)
	}
	row := s.db.QueryRowContext(ctx, query, args...)
	book, err := scanCatalogBook(row)
	if errors.Is(err, sql.ErrNoRows) {
		return store.CatalogBook{}, store.ErrNotFound
	}
	return book, err
}

// CatalogBooksByIDs answers CatalogBookByID for many books at once.
//
// The per-book answer is a round trip each. A shelf with tens of thousands
// of books cannot be drawn that way, so the ids go out in chunks: one query
// per chunk, never more bound variables than SQLite allows.
func (s *Store) CatalogBooksByIDs(
	ctx context.Context, viewerID string, ids []string,
) (map[string]store.CatalogBook, error) {
	const chunk = 4096
	out := make(map[string]store.CatalogBook, len(ids))
	seen := make(map[string]bool, len(ids))
	batch := make([]string, 0, chunk)
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		placeholders, args := inArgs(batch)
		query := `SELECT ` + bookColumns + ` FROM books b WHERE b.id IN (` + placeholders + `)`
		if viewerID != "" {
			query += ` AND EXISTS (SELECT 1 FROM user_folders uf
				WHERE uf.folder_id = b.folder_id AND uf.user_id = ?)`
			args = append(args, viewerID)
		}
		rows, err := s.db.QueryContext(ctx, query, args...)
		if err != nil {
			return err
		}
		for rows.Next() {
			book, err := scanCatalogBook(rows)
			if err != nil {
				rows.Close()
				return err
			}
			out[book.ID] = book
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
		batch = batch[:0]
		return nil
	}
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		batch = append(batch, id)
		if len(batch) >= chunk {
			if err := flush(); err != nil {
				return nil, err
			}
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return out, nil
}

// CatalogBookByDigest finds an active book by content digest. Two
// folders may hold the same bytes; the oldest row wins, so the answer
// does not change as the catalog grows.
func (s *Store) CatalogBookByDigest(
	ctx context.Context, viewerID, sha string,
) (store.CatalogBook, error) {
	query := `SELECT ` + bookColumns + `
		   FROM books b
		  WHERE b.content_sha256 = ? AND b.status = 'active'`
	args := []any{sha}
	if viewerID != "" {
		query += ` AND EXISTS (SELECT 1 FROM user_folders uf
			WHERE uf.folder_id = b.folder_id AND uf.user_id = ?)`
		args = append(args, viewerID)
	}
	query += `
		  ORDER BY b.created_at, b.id
		  LIMIT 1`
	row := s.db.QueryRowContext(ctx, query, args...)
	book, err := scanCatalogBook(row)
	if errors.Is(err, sql.ErrNoRows) {
		return store.CatalogBook{}, store.ErrNotFound
	}
	return book, err
}

func (s *Store) CatalogBookByPartialMD5(
	ctx context.Context, viewerID, partialMD5 string,
) (store.CatalogBook, error) {
	if partialMD5 == "" {
		return store.CatalogBook{}, store.ErrNotFound
	}
	grant := func(alias string) string {
		if viewerID == "" {
			return ""
		}
		return ` AND EXISTS (SELECT 1 FROM user_folders uf
			WHERE uf.folder_id = ` + alias + `.folder_id AND uf.user_id = ?)`
	}
	args := []any{partialMD5}
	query := `SELECT ` + bookColumns + `
		   FROM books b
		  WHERE b.partial_md5 = ? AND b.status = 'active'` + grant("b") + `
		    AND (SELECT COUNT(DISTINCT b2.content_sha256) FROM books b2
		          WHERE b2.partial_md5 = b.partial_md5 AND b2.status = 'active'` + grant("b2") + `) = 1
		  ORDER BY b.created_at, b.id
		  LIMIT 1`
	if viewerID != "" {
		args = append(args, viewerID, viewerID)
	}
	row := s.db.QueryRowContext(ctx, query, args...)
	book, err := scanCatalogBook(row)
	if errors.Is(err, sql.ErrNoRows) {
		return store.CatalogBook{}, store.ErrNotFound
	}
	return book, err
}

func (s *Store) ListCatalogBooks(
	ctx context.Context, viewerID, folderID string, after *store.CatalogBookCursor, limit int,
) ([]store.CatalogBook, error) {
	return s.listCatalogBooks(ctx, viewerID, folderID, after, limit, true, false)
}

func (s *Store) ListRecentCatalogBooks(
	ctx context.Context, viewerID, folderID string, before *store.CatalogBookCursor, limit int,
) ([]store.CatalogBook, error) {
	return s.listCatalogBooks(ctx, viewerID, folderID, before, limit, false, false)
}

func (s *Store) ListRecentLibraryBooks(
	ctx context.Context, viewerID string, before *store.CatalogBookCursor, limit int,
) ([]store.CatalogBook, error) {
	if limit <= 0 {
		limit = 50
	}
	query := `SELECT ` + bookColumns + ` FROM books b WHERE b.status = 'active'`
	var args []any
	if viewerID != "" {
		query += ` AND EXISTS (SELECT 1 FROM user_folders uf
			WHERE uf.folder_id = b.folder_id AND uf.user_id = ?)`
		args = append(args, viewerID)
	}
	if before != nil {
		query += ` AND (b.created_at, b.id) < (?, ?)`
		args = append(args, formatTime(before.CreatedAt), before.ID)
	}
	query += ` ORDER BY b.created_at DESC, b.id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	books := []store.CatalogBook{}
	for rows.Next() {
		book, err := scanCatalogBook(rows)
		if err != nil {
			return nil, err
		}
		books = append(books, book)
	}
	return books, rows.Err()
}

// ListAudiobookCatalogBooks pages the same books, keeping only those with
// a playable audiobook (see playableAudiobookClause).
func (s *Store) ListAudiobookCatalogBooks(
	ctx context.Context, viewerID, folderID string, cursor *store.CatalogBookCursor, limit int, ascending bool,
) ([]store.CatalogBook, error) {
	return s.listCatalogBooks(ctx, viewerID, folderID, cursor, limit, ascending, true)
}

// listCatalogBooks pages a folder's books in either direction. Only
// active books are listed. A missing book is one this server will refuse
// to serve — its download is a 410 and so is its cover — so listing it
// would be advertising something unopenable. It keeps its row and its
// readers' work mappings, and it returns to the listing whole the moment
// a complete pass sees its file again.
func (s *Store) listCatalogBooks(
	ctx context.Context, viewerID, folderID string, cursor *store.CatalogBookCursor, limit int, ascending bool, playableOnly bool,
) ([]store.CatalogBook, error) {
	if _, err := s.FolderByID(ctx, viewerID, folderID); err != nil {
		return nil, err
	}
	query := `SELECT ` + bookColumns + ` FROM books b
		 WHERE b.folder_id = ? AND b.status = 'active'`
	args := []any{folderID}
	if playableOnly {
		clause, clauseArgs := playableAudiobookClause(viewerID, false, false)
		query += ` AND ` + clause
		args = append(args, clauseArgs...)
	}
	return s.pageCatalogBooks(ctx, query, args, cursor, limit, ascending)
}

func (s *Store) ListTranscribedCatalogBooks(
	ctx context.Context, viewerID, folderID string, cursor *store.CatalogBookCursor, limit int, ascending, includeShelf bool,
) ([]store.CatalogBook, error) {
	if viewerID == "" {
		return nil, store.ErrNotFound
	}
	query := `SELECT ` + bookColumns + ` FROM books b
		WHERE b.status = 'active' AND b.content_sha256 <> ''
		  AND EXISTS (SELECT 1 FROM user_folders uf WHERE uf.folder_id = b.folder_id AND uf.user_id = ?)`
	args := []any{viewerID}
	if folderID != "" {
		query += ` AND b.folder_id = ?`
		args = append(args, folderID)
	}
	local, localArgs := playableAudiobookClause(viewerID, false, true)
	query += ` AND (` + local
	args = append(args, localArgs...)
	if includeShelf {
		query += ` OR EXISTS (SELECT 1 FROM audiobook_links al
			WHERE al.book_id = b.id AND al.user_id = ? AND al.state = 'active'
			  AND al.edition_sha = b.content_sha256
			  AND CASE WHEN json_valid(al.mapping) THEN json_type(al.mapping, '$.transcribed') = 'true' END)`
		args = append(args, viewerID)
	}
	return s.pageCatalogBooks(ctx, query+`)`, args, cursor, limit, ascending)
}

func (s *Store) pageCatalogBooks(
	ctx context.Context, query string, args []any, cursor *store.CatalogBookCursor, limit int, ascending bool,
) ([]store.CatalogBook, error) {
	if limit <= 0 {
		limit = 50
	}
	if cursor != nil {
		if ascending {
			query += ` AND (b.created_at, b.id) > (?, ?)`
		} else {
			query += ` AND (b.created_at, b.id) < (?, ?)`
		}
		args = append(args, formatTime(cursor.CreatedAt), cursor.ID)
	}
	if ascending {
		query += ` ORDER BY b.created_at, b.id`
	} else {
		query += ` ORDER BY b.created_at DESC, b.id DESC`
	}
	query += ` LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	books := []store.CatalogBook{}
	for rows.Next() {
		book, err := scanCatalogBook(rows)
		if err != nil {
			return nil, err
		}
		books = append(books, book)
	}
	return books, rows.Err()
}

// CatalogBookRelationsForBooks reads a whole page's contributors and
// series in bounded batched queries rather than per book (ADR-0015): a
// shelf of fifty books never costs a hundred round trips.
func (s *Store) CatalogBookRelationsForBooks(
	ctx context.Context, userID string, bookIDs []string,
) (store.CatalogBookRelations, error) {
	out := store.CatalogBookRelations{
		Contributors:         map[string][]store.BookContributor{},
		Series:               map[string][]store.BookSeries{},
		SeriesSource:         map[string]store.SeriesSource{},
		SeriesClaimUpdatedAt: map[string]*time.Time{},
		Tags:                 map[string][]string{},
		Identifiers:          map[string][]store.BookIdentifier{},
		Languages:            map[string][]string{},
	}
	if len(bookIDs) == 0 {
		return out, nil
	}
	var err error
	bookIDs, err = s.visibleBookIDs(ctx, userID, bookIDs)
	if err != nil || len(bookIDs) == 0 {
		return out, err
	}
	placeholders, args := inArgs(bookIDs)
	readerScope := userID
	if readerScope == "" {
		readerScope = store.NoReaderScope
	}
	for _, bookID := range bookIDs {
		out.SeriesSource[bookID] = store.SeriesSourceFolder
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT bc.book_id, c.id, c.name, c.normalized_name, bc.role, bc.position
		 FROM book_contributors bc
		 JOIN contributors c ON c.id = bc.contributor_id
		 WHERE bc.book_id IN (`+placeholders+`)
		 ORDER BY bc.book_id, bc.role, bc.position, c.normalized_name, c.id`,
		args...)
	if err != nil {
		return out, err
	}
	if err := eachRow(rows, func(scan func(...any) error) error {
		var bookID string
		var c store.BookContributor
		if err := scan(&bookID, &c.ContributorID, &c.Name, &c.NormalizedName,
			&c.Role, &c.Position); err != nil {
			return err
		}
		out.Contributors[bookID] = append(out.Contributors[bookID], c)
		return nil
	}); err != nil {
		return out, err
	}

	// Series resolve through the reader's override layers (ADR-0018),
	// so this one relation is asked on behalf of somebody. The rest of
	// the catalog is shared and is not.
	rows, err = s.db.QueryContext(ctx,
		effectiveSeriesCTE+
			`SELECT e.book_id, n.series_id, n.name, n.normalized_name,
			        e.position, e.source
			 FROM eff_series e
			 JOIN series_names n ON n.series_id = e.series_id
			 WHERE e.book_id IN (`+placeholders+`)
			 ORDER BY e.book_id, n.normalized_name, n.series_id`,
		seriesReadArgs(userID, args...)...)
	if err != nil {
		return out, err
	}
	if err := eachRow(rows, func(scan func(...any) error) error {
		var bookID string
		var sr store.BookSeries
		var position sql.NullFloat64
		if err := scan(&bookID, &sr.SeriesID, &sr.Name, &sr.NormalizedName,
			&position, &sr.Source); err != nil {
			return err
		}
		if position.Valid {
			p := position.Float64
			sr.Position = &p
		}
		out.Series[bookID] = append(out.Series[bookID], sr)
		return nil
	}); err != nil {
		return out, err
	}

	// A claim can deliberately contain no memberships, so its source and
	// revision cannot be derived from the effective membership rows.
	rows, err = s.db.QueryContext(ctx, `SELECT book_id, scope_user, updated_at
		FROM book_series_overrides
		WHERE book_id IN (`+placeholders+`) AND scope_user IN ('', ?)
		AND deleted_at IS NULL`, append(args, readerScope)...)
	if err != nil {
		return out, err
	}
	if err := eachRow(rows, func(scan func(...any) error) error {
		var bookID, scopeUser, updatedAt string
		if err := scan(&bookID, &scopeUser, &updatedAt); err != nil {
			return err
		}
		shared := scopeUser == store.SharedSeriesScope &&
			out.SeriesSource[bookID] == store.SeriesSourceFolder
		if scopeUser == readerScope || shared {
			at, err := parseTime(updatedAt)
			if err != nil {
				return err
			}
			out.SeriesSource[bookID] = store.SeriesSourceShared
			// Not scopeUser == userID: a signed-out caller has a userID of
			// "", which is also the shared scope, and would be handed every
			// other reader's shared claim as if it were their own.
			if userID != "" && scopeUser == readerScope {
				out.SeriesSource[bookID] = store.SeriesSourcePersonal
			}
			out.SeriesClaimUpdatedAt[bookID] = &at
		}
		return nil
	}); err != nil {
		return out, err
	}
	if err := s.catalogDescriptiveRelations(ctx, placeholders, args, &out); err != nil {
		return out, err
	}
	return out, nil
}

// catalogDescriptiveRelations reads the subjects, identifiers and
// languages a book page shows, one query each for the whole page.
func (s *Store) catalogDescriptiveRelations(
	ctx context.Context, placeholders string, args []any, out *store.CatalogBookRelations,
) error {
	rows, err := s.db.QueryContext(ctx,
		`SELECT m.book_id, t.name FROM book_tags m
		 JOIN tags t ON t.id = m.tag_id
		 WHERE m.book_id IN (`+placeholders+`)
		 ORDER BY m.book_id, t.normalized_name, t.id`, args...)
	if err != nil {
		return err
	}
	if err := eachRow(rows, func(scan func(...any) error) error {
		var bookID, name string
		if err := scan(&bookID, &name); err != nil {
			return err
		}
		out.Tags[bookID] = append(out.Tags[bookID], name)
		return nil
	}); err != nil {
		return err
	}
	rows, err = s.db.QueryContext(ctx,
		`SELECT book_id, scheme, value FROM book_identifiers
		 WHERE book_id IN (`+placeholders+`)
		 ORDER BY book_id, scheme, value`, args...)
	if err != nil {
		return err
	}
	if err := eachRow(rows, func(scan func(...any) error) error {
		var bookID string
		var id store.BookIdentifier
		if err := scan(&bookID, &id.Scheme, &id.Value); err != nil {
			return err
		}
		out.Identifiers[bookID] = append(out.Identifiers[bookID], id)
		return nil
	}); err != nil {
		return err
	}
	rows, err = s.db.QueryContext(ctx,
		`SELECT book_id, language FROM book_languages
		 WHERE book_id IN (`+placeholders+`)
		 ORDER BY book_id, language`, args...)
	if err != nil {
		return err
	}
	return eachRow(rows, func(scan func(...any) error) error {
		var bookID, language string
		if err := scan(&bookID, &language); err != nil {
			return err
		}
		out.Languages[bookID] = append(out.Languages[bookID], language)
		return nil
	})
}

// CatalogSeriesVolumesForBooks expands the primary series of the seed
// books into every active volume visible to the reader. "Primary" is the first
// effective membership in catalog order, which is the same membership
// the Android client puts in its singular series fields.
func (s *Store) CatalogSeriesVolumesForBooks(
	ctx context.Context, userID, folderID string, bookIDs []string,
) ([]store.CatalogSeriesVolume, error) {
	if len(bookIDs) == 0 {
		return []store.CatalogSeriesVolume{}, nil
	}
	if _, err := s.FolderByID(ctx, userID, folderID); err != nil {
		return nil, err
	}
	var err error
	bookIDs, err = s.visibleBookIDs(ctx, userID, bookIDs)
	if err != nil || len(bookIDs) == 0 {
		return []store.CatalogSeriesVolume{}, err
	}
	placeholders, ids := inArgs(bookIDs)
	args := seriesReadArgs(userID, append([]any{folderID}, ids...)...)
	visible := ""
	if userID != "" {
		visible = ` AND EXISTS (SELECT 1 FROM user_folders uf
			WHERE uf.folder_id = b.folder_id AND uf.user_id = ?)`
		args = append(args, userID)
	}
	rows, err := s.db.QueryContext(ctx,
		effectiveSeriesCTE+`,
primary_series AS (
    SELECT e.book_id, e.series_id, e.position,
           n.name, n.normalized_name,
           ROW_NUMBER() OVER (
               PARTITION BY e.book_id
               ORDER BY n.normalized_name, e.series_id
           ) AS primary_rank
      FROM eff_series e
      JOIN series_names n ON n.series_id = e.series_id
),
wanted_series AS (
    SELECT DISTINCT p.series_id
      FROM primary_series p
      JOIN books seed ON seed.id = p.book_id
     WHERE p.primary_rank = 1
       AND seed.folder_id = ? AND seed.status = 'active'
       AND p.book_id IN (`+placeholders+`)
)
SELECT p.series_id, p.name, p.position,
       b.id, b.folder_id, b.title, b.media_type, b.created_at
  FROM primary_series p
  JOIN wanted_series w ON w.series_id = p.series_id
  JOIN books b ON b.id = p.book_id
 WHERE p.primary_rank = 1
   AND b.status = 'active'`+visible+`
 ORDER BY p.normalized_name, p.series_id,
          p.position IS NULL, p.position, b.created_at, b.id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []store.CatalogSeriesVolume{}
	for rows.Next() {
		var v store.CatalogSeriesVolume
		var position sql.NullFloat64
		var created string
		if err := rows.Scan(&v.SeriesID, &v.SeriesName,
			&position, &v.BookID, &v.FolderID, &v.Title,
			&v.MediaType, &created); err != nil {
			return nil, err
		}
		if position.Valid {
			p := position.Float64
			v.Position = &p
		}
		if v.CreatedAt, err = parseTime(created); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// CatalogAuthorsForBooks feeds the identity backfill that links a
// catalog book to a sync work, which needs a title and its authors and
// nothing else.
func (s *Store) CatalogAuthorsForBooks(
	ctx context.Context, viewerID string, bookIDs []string,
) (map[string][]string, error) {
	out := map[string][]string{}
	if len(bookIDs) == 0 {
		return out, nil
	}
	placeholders, args := inArgs(bookIDs)
	args = append(args, store.ContributorRoleAuthor)
	query :=
		`SELECT bc.book_id, c.name
		 FROM book_contributors bc
		 JOIN contributors c ON c.id = bc.contributor_id
		 JOIN books b ON b.id = bc.book_id
		 WHERE bc.book_id IN (` + placeholders + `) AND bc.role = ?`
	if viewerID != "" {
		query += ` AND EXISTS (SELECT 1 FROM user_folders uf
			WHERE uf.folder_id = b.folder_id AND uf.user_id = ?)`
		args = append(args, viewerID)
	}
	query += ` ORDER BY bc.book_id, bc.position, c.normalized_name`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	if err := eachRow(rows, func(scan func(...any) error) error {
		var bookID, name string
		if err := scan(&bookID, &name); err != nil {
			return err
		}
		out[bookID] = append(out[bookID], name)
		return nil
	}); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) AvailableBookMediaTypes(ctx context.Context, viewerID, folderID string) ([]string, error) {
	if _, err := s.FolderByID(ctx, viewerID, folderID); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT DISTINCT media_type FROM books
		 WHERE folder_id = ? AND status = 'active' AND media_type <> ''
		 ORDER BY media_type`, folderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	types := []string{}
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		types = append(types, t)
	}
	return types, rows.Err()
}

// ResolveCatalogBookWork joins a shared catalog book to one of the
// caller's own works, in one transaction, so that the work resolution
// and the mapping cannot disagree.
//
// The catalog is shared; this mapping never is. Two readers of the same
// file get two work ids and neither can observe the other's.
//
// A low-confidence or conflicting resolution links nothing: guessing
// would attach one reader's history to another book, which is the one
// mistake here that cannot be undone from the outside.
func (s *Store) ResolveCatalogBookWork(
	ctx context.Context,
	userID, bookID string,
	proposed store.Work,
	editions []store.Edition,
	ids []store.Identifier,
	confirmed bool,
	at time.Time,
) (store.WorkResolution, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return store.WorkResolution{}, err
	}
	defer tx.Rollback()
	if err := lockWorkGraph(ctx, tx, userID); err != nil {
		return store.WorkResolution{}, err
	}
	result, err := resolveCatalogBookWorkTx(ctx, tx, userID, bookID, proposed, editions, ids, confirmed, at)
	if err != nil || len(result.ConflictingWorkIDs) > 0 || result.Confidence == "low" {
		return result, err
	}
	if err := tx.Commit(); err != nil {
		return store.WorkResolution{}, err
	}
	return result, nil
}

func resolveCatalogBookWorkTx(ctx context.Context, tx *sql.Tx, userID, bookID string, proposed store.Work, editions []store.Edition, ids []store.Identifier, confirmed bool, at time.Time) (store.WorkResolution, error) {
	var folderID string
	err := tx.QueryRowContext(ctx, `SELECT b.folder_id FROM books b
		WHERE b.id = ? AND EXISTS (SELECT 1 FROM user_folders uf
			WHERE uf.folder_id = b.folder_id AND uf.user_id = ?)`, bookID, userID).Scan(&folderID)
	if errors.Is(err, sql.ErrNoRows) {
		return store.WorkResolution{}, store.ErrNotFound
	}
	if err != nil {
		return store.WorkResolution{}, err
	}
	result, err := resolveWorkTx(ctx, tx, userID, proposed, editions,
		store.CatalogWorkIdentifiers(bookID, ids), confirmed)
	if err != nil || len(result.ConflictingWorkIDs) > 0 || result.Confidence == "low" {
		return result, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO user_book_works
		 (user_id, folder_id, book_id, work_id, created_at)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT (user_id, book_id) DO NOTHING`,
		userID, folderID, bookID, result.WorkID, formatTime(at)); err != nil {
		return store.WorkResolution{}, err
	}
	// A book already mapped to a different work is a conflict rather
	// than a silent re-point: the reader's positions are recorded
	// against the work they already have.
	var existing string
	if err := tx.QueryRowContext(ctx, `SELECT work_id FROM user_book_works WHERE user_id = ? AND book_id = ?`,
		userID, bookID).Scan(&existing); err != nil {
		return store.WorkResolution{}, err
	}
	if existing != result.WorkID {
		return store.WorkResolution{}, store.ErrConflict
	}
	return result, nil
}

func (s *Store) UserBookWork(ctx context.Context, userID, bookID string) (store.UserBookWork, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT user_id, folder_id, book_id, work_id, created_at
		 FROM user_book_works ubw WHERE user_id = ? AND book_id = ?
		 AND EXISTS (SELECT 1 FROM user_folders uf
			WHERE uf.folder_id = ubw.folder_id AND uf.user_id = ?)`, userID, bookID, userID)
	out, err := scanUserBookWork(row)
	if errors.Is(err, sql.ErrNoRows) {
		return store.UserBookWork{}, store.ErrNotFound
	}
	return out, err
}

func scanUserBookWork(row interface{ Scan(...any) error }) (store.UserBookWork, error) {
	var (
		out       store.UserBookWork
		createdAt string
	)
	if err := row.Scan(&out.UserID, &out.FolderID, &out.BookID, &out.WorkID,
		&createdAt); err != nil {
		return store.UserBookWork{}, err
	}
	var err error
	out.CreatedAt, err = parseTime(createdAt)
	return out, err
}

// WorksWithCatalogMappings deliberately skips the grant filter that
// WorkBookIDs applies. It answers whether a catalog book still maps this
// work at all, which is what decides whether the reader may delete it
// (ADR-0024): a folder that was revoked hides the book, it does not
// unmap it, and offering a delete the write path would refuse is worse
// than offering none.
func (s *Store) WorksWithCatalogMappings(
	ctx context.Context, userID string, workIDs []string,
) (map[string]bool, error) {
	mapped := make(map[string]bool, len(workIDs))
	if userID == "" || len(workIDs) == 0 {
		return mapped, nil
	}
	args := make([]any, 0, len(workIDs)+1)
	args = append(args, userID)
	for _, id := range workIDs {
		mapped[id] = false
		args = append(args, id)
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT DISTINCT work_id FROM user_book_works
		 WHERE user_id = ? AND work_id IN (`+
			strings.TrimSuffix(strings.Repeat("?,", len(args)-1), ",")+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		mapped[id] = true
	}
	return mapped, rows.Err()
}

func (s *Store) WorkBookIDs(ctx context.Context, userID, workID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT ubw.book_id FROM user_book_works ubw
		 WHERE ubw.user_id = ? AND ubw.work_id = ?
		 AND EXISTS (SELECT 1 FROM user_folders uf
			WHERE uf.folder_id = ubw.folder_id AND uf.user_id = ?)
		 ORDER BY ubw.book_id`, userID, workID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// WorkBookIDsAll answers WorkBookIDs for every work the caller can see, in
// one query. The per-work answer is a round trip each, and a library of tens
// of thousands of works cannot be drawn that way.
func (s *Store) WorkBookIDsAll(ctx context.Context, userID string) (map[string][]string, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT ubw.work_id, ubw.book_id FROM user_book_works ubw
		 WHERE ubw.user_id = ?
		 AND EXISTS (SELECT 1 FROM user_folders uf
			WHERE uf.folder_id = ubw.folder_id AND uf.user_id = ?)
		 ORDER BY ubw.work_id, ubw.book_id`, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	mapped := map[string][]string{}
	for rows.Next() {
		var workID, bookID string
		if err := rows.Scan(&workID, &bookID); err != nil {
			return nil, err
		}
		mapped[workID] = append(mapped[workID], bookID)
	}
	return mapped, rows.Err()
}

// inArgs builds an IN list. Ids are always bound, never interpolated.
func inArgs(ids []string) (string, []any) {
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	return strings.Join(placeholders, ","), args
}

func (s *Store) visibleBookIDs(ctx context.Context, viewerID string, ids []string) ([]string, error) {
	if viewerID == "" || len(ids) == 0 {
		return ids, nil
	}
	placeholders, args := inArgs(ids)
	args = append(args, viewerID)
	rows, err := s.db.QueryContext(ctx, `SELECT b.id FROM books b
		WHERE b.id IN (`+placeholders+`)
		AND EXISTS (SELECT 1 FROM user_folders uf
			WHERE uf.folder_id = b.folder_id AND uf.user_id = ?)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func eachRow(rows *sql.Rows, each func(scan func(...any) error) error) error {
	defer rows.Close()
	for rows.Next() {
		if err := each(rows.Scan); err != nil {
			return err
		}
	}
	return rows.Err()
}

// CatalogBookIdentifiers reads the publication identifiers a pass found
// in one book — its dc:identifier entries and whatever Calibre records.
// They are the strongest evidence for joining a catalog book to a work
// that is not the file's own digest.
func (s *Store) CatalogBookIdentifiers(
	ctx context.Context, viewerID, bookID string,
) ([]store.BookIdentifier, error) {
	if _, err := s.CatalogBookByID(ctx, viewerID, bookID); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT scheme, value FROM book_identifiers
		 WHERE book_id = ? ORDER BY scheme, value`, bookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []store.BookIdentifier{}
	for rows.Next() {
		var id store.BookIdentifier
		if err := rows.Scan(&id.Scheme, &id.Value); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
