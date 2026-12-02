env "local" {
  migration {
    dir = "file://db/migrations"
  }

  src = "file://db/query/schema.sql"
  dev = "docker://postgres/16/dev?search_path=public"
}
