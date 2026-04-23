-- Additional indexes for performance
CREATE INDEX IF NOT EXISTS idx_chunks_file_id ON chunks(file_id);
CREATE INDEX IF NOT EXISTS idx_chunk_locations_chunk_id ON chunk_locations(chunk_id);
CREATE INDEX IF NOT EXISTS idx_chunk_locations_node_id ON chunk_locations(node_id);
CREATE INDEX IF NOT EXISTS idx_storage_nodes_status ON storage_nodes(status);