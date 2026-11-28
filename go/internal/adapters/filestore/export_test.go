package filestore

// Dir returns the directory of r. It exists so tests can inspect the
// on-disk layout (temp files, corrupt fixtures).
func Dir(r *Repo) string { return r.dir }
