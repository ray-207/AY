package handlers

import(
	"database/sql"
	threadv1 "AyBackend/gen/thread/v1"
	"AyBackend/Services/ThreadService/storage"
)

type ThreadHandler struct {
	threadv1.UnimplementedThreadServiceServer

	DB *sql.DB
	Supabase *storage.SupabaseStorage
}