resource "nirvana_compute_volume" "example_compute_volume" {
  name = "my-data-volume"
  project_id = "123e4567-e89b-12d3-a456-426614174000"
  region = "us-sva-2"
  size = 100
  type = "abs"
  source_snapshot_id = "123e4567-e89b-12d3-a456-426614174000"
  tags = ["production", "ethereum"]
  vm_id = "123e4567-e89b-12d3-a456-426614174000"
}
