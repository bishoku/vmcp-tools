# Error handling

Agree on required sources first. Propagate required failures. For optional sources, represent absence explicitly and preserve valid zero counts. Use separate calls for independent recovery. Never reuse partially decoded parallel results. Bound page counts and communicate truncation. Test host failures with a native Batch callback returning an error. Keep credentials and raw response bodies out of errors.
