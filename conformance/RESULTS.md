# FastAPI公式テストの結果

`go run ./conformance` が書き出したものです。手順は[README](README.md)にあります。

| 結果 | 件数 |
|---|---:|
| 成功 | 4911 |
| 失敗 | 8 |
| 対象外 | 423 |
| スキップ(公式テスト自身の判断) | 23 |

## 失敗と対象外の理由

| 区分 | 理由 | 件数 |
|---|---|---:|
| 対象外 | anyioのtrioバックエンドを使う。trioは `_ctypes` とソケットを必要とする | 233 |
| 対象外 | 例がargon2-cffi(C拡張)でパスワードをハッシュ化する | 70 |
| 対象外 | 別スレッドで動くこと、スレッドの上限、スレッドどうしの同期を確かめている | 52 |
| 対象外 | 子プロセスを起動する(`git`、または別のPython) | 45 |
| 対象外 | fastmcpがcryptography(Rustの拡張)を読み込む | 11 |
| 対象外 | 例がSQLiteを使う。`_sqlite3` がない | 8 |
| 対象外 | ソケットで待ち受けるサーバーを立てる | 2 |
| 対象外 | 外部へのHTTPS接続を準備する。`_ssl` がない | 2 |
| 失敗 | テストが `unittest.mock` の `autospec` で `APIRoute.get_route_handler` を差し替える。Cythonで変換した関数は `types.FunctionType` ではないので引数の数が合わず、`TypeError` になる | 3 |
| 失敗 | Cythonで変換した関数はPythonの呼び出し履歴に載らない。`warnings.warn` の `stacklevel` が数える段がずれ、警告が利用者のコードではない行を指す | 2 |
| 失敗 | Cythonで変換した非同期ジェネレーターは、一度も読まれずに破棄されると「awaitされなかった」という警告を出す。HEADでは本文のストリームを読まないため、この警告をpytestが失敗として扱う。応答そのものは正しい | 1 |
| 失敗 | pydantic-extra-typesの `Color` を変換できない。FastAPIは起動時に見つかった場合だけ対応を登録するが、焼き込んだ構成にこのパッケージを含めていない | 1 |
| 失敗 | Cythonで変換した関数は、型の注釈をソースの文字列のまま持つ。`fastapi.applications` と `fastapi.routing` で同じ型の書き方が違う(`Dependency` と `params.Dependency`)ため、文字列では一致しない | 1 |

## 一覧

`×` の後ろは、引数を変えて繰り返すテストの件数です。

### 対象外: anyioのtrioバックエンドを使う。trioは `_ctypes` とソケットを必要とする

- `tests/test_async_dependency_cleanup.py::test_cancel_scope_dependency_and_mixed_cleanup_order` ×16
- `tests/test_async_dependency_cleanup.py::test_cancellation_waits_for_async_dependency_cleanup` ×6
- `tests/test_async_dependency_cleanup.py::test_cleanup_after_later_dependency_fails` ×8
- `tests/test_async_dependency_cleanup.py::test_cleanup_error_preserves_context_and_remaining_cleanup` ×2
- `tests/test_async_dependency_cleanup.py::test_cleanup_follows_the_overridden_dependency` ×2
- `tests/test_async_dependency_cleanup.py::test_dependency_can_limit_its_own_cleanup` ×2
- `tests/test_async_dependency_cleanup.py::test_dependency_entry_remains_cancellable`
- `tests/test_async_dependency_cleanup.py::test_pending_cancellation_without_async_yield_keeps_response_timing` ×5
- `tests/test_async_dependency_cleanup.py::test_response_remains_cancellable_after_function_cleanup` ×2
- `tests/test_async_dependency_cleanup.py::test_task_group_dependency_exits_in_its_original_task` ×4
- `tests/test_async_dependency_cleanup.py::test_task_group_failure_preserves_error_and_finishes_cleanup` ×4
- `tests/test_concurrency.py::test_cancellation_waits_for_worker_and_cleanup` ×2
- `tests/test_concurrency.py::test_cancelled_body_exits_in_worker`
- `tests/test_concurrency.py::test_cancelled_request_closes_nested_sync_dependencies` ×2
- `tests/test_concurrency.py::test_cancelled_scope_exits_before_next_checkpoint`
- `tests/test_concurrency.py::test_cancelled_wait_for_worker_does_not_enter_or_exit`
- `tests/test_concurrency.py::test_cleanup_does_not_need_default_worker_capacity` ×2
- `tests/test_concurrency.py::test_cleanup_exception_propagates` ×3
- `tests/test_concurrency.py::test_contextmanager_returns_value_and_exits_in_worker`
- `tests/test_concurrency.py::test_exit_receives_body_exception` ×4
- `tests/test_concurrency.py::test_failed_enter_does_not_call_exit` ×2
- `tests/test_datastructures.py::test_upload_file`
- `tests/test_dependency_concurrency.py::test_app_can_be_reused_across_event_loops`
- `tests/test_dependency_concurrency.py::test_cached_reuse_and_separate_executions_with_default_dependencies` ×2
- `tests/test_dependency_concurrency.py::test_cached_value_only_uses_capacity_from_the_first_declaration` ×2
- `tests/test_dependency_concurrency.py::test_cancellation_holds_capacity_until_sync_cleanup_finishes` ×2
- `tests/test_dependency_concurrency.py::test_cancellation_waiting_for_entry_worker_releases_ownership`
- `tests/test_dependency_concurrency.py::test_cancelled_admission_cleans_up_earlier_dependency` ×2
- `tests/test_dependency_concurrency.py::test_cancelled_waiter_does_not_leak_capacity` ×2
- `tests/test_dependency_concurrency.py::test_capacity_follows_scope_through_streaming_and_background_work` ×2
- `tests/test_dependency_concurrency.py::test_cleanup_can_own_a_task_group` ×4
- `tests/test_dependency_concurrency.py::test_copied_declaration_uses_its_configured_limit` ×5
- `tests/test_dependency_concurrency.py::test_declaration_survives_parameterless_and_inferred_dependencies` ×4
- `tests/test_dependency_concurrency.py::test_discarded_declaration_releases_semaphore`
- `tests/test_dependency_concurrency.py::test_errors_return_capacity` ×4
- `tests/test_dependency_concurrency.py::test_override_installed_by_earlier_dependency_applies_immediately`
- `tests/test_dependency_concurrency.py::test_resource_limit_allows_sync_endpoint_and_response_validation` ×4
- `tests/test_dependency_concurrency.py::test_separate_declarations_are_independent_even_with_identical_annotations` ×2
- `tests/test_dependency_concurrency.py::test_shared_declaration_limits_across_apps` ×2
- `tests/test_dependency_concurrency.py::test_shared_declaration_limits_both_routes_before_worker_entry` ×8
- `tests/test_dependency_concurrency.py::test_websocket_cleanup_releases_capacity_for_waiting_http_request` ×2
- `tests/test_dependency_concurrency_annotations.py::test_alias_shares_its_limit_with_an_evaluated_signature`
- `tests/test_frontend.py::test_frontend_dependency_restores_existing_dependency_stacks`
- `tests/test_parameter_extraction.py::test_form_extraction_has_linear_scan_cost` ×6
- `tests/test_parameter_extraction.py::test_form_union_normalization_has_linear_scan_cost` ×2
- `tests/test_parameter_extraction.py::test_model_before_validator_receives_ignored_extras` ×3
- `tests/test_request_body_limits.py::test_base_http_middleware_preserves_413` ×8
- `tests/test_request_body_limits.py::test_body_limit_counts_actual_bytes` ×5
- `tests/test_request_body_limits.py::test_body_limit_does_not_hide_unrelated_exception_groups` ×6
- `tests/test_request_body_limits.py::test_body_parsing_without_limit_preserves_existing_error_response`
- `tests/test_request_body_limits.py::test_boundary_sizes` ×6
- `tests/test_request_body_limits.py::test_direct_api_route`
- `tests/test_request_body_limits.py::test_group_with_a_limit_error_preserves_other_errors`
- `tests/test_request_body_limits.py::test_limit_stops_consumption_before_endpoint`
- `tests/test_request_body_limits.py::test_limits_when_middleware_reads_the_body` ×4
- `tests/test_request_body_limits.py::test_mount_in_an_included_router_inherits_its_limit`
- `tests/test_request_body_limits.py::test_mounted_app_returns_413_when_middleware_reads_body` ×4
- `tests/test_request_body_limits.py::test_mounts_inherit_and_override` ×6
- `tests/test_request_body_limits.py::test_multipart_rejection_closes_temporary_files`
- `tests/test_request_body_limits.py::test_nested_limit_precedence` ×12
- `tests/test_request_body_limits.py::test_operation_methods_forward_limits` ×20
- `tests/test_request_body_limits.py::test_query_and_headers_do_not_count_as_body` ×2
- `tests/test_request_body_limits.py::test_shared_frontend_uses_each_inclusions_body_limit`
- `tests/test_request_body_limits.py::test_shared_router_has_independent_inclusion_defaults`
- `tests/test_router_include_context.py::test_apirouter_handle_fallback_without_include_context`
- `tests/test_router_include_context.py::test_included_api_route_without_app_scope_returns_405_response`
- `tests/test_router_include_context.py::test_included_unknown_route_is_ignored_and_can_return_default_404`
- `tests/test_stream_cancellation.py::test_jsonl_stream_cancellation`
- `tests/test_stream_cancellation.py::test_raw_stream_cancellation`
- `tests/test_telemetry/test_background.py::test_background_task_spans` ×2
- `tests/test_telemetry/test_data.py::test_data_is_local_to_each_request_and_cleared_afterwards`
- `tests/test_telemetry/test_data.py::test_excluded_request_does_not_use_outer_telemetry` ×2
- `tests/test_telemetry/test_data.py::test_excluded_request_restores_context_after_error` ×2
- `tests/test_telemetry/test_data.py::test_included_request_inside_excluded_request`
- `tests/test_tutorial/test_async_tests/test_main_a.py::test_async_testing`
- `tests/test_tutorial/test_async_tests/test_main_a.py::test_root`
- `tests/test_upload_file_read_position.py::test_failed_automatic_file_read_restores_position`

### 対象外: 例がargon2-cffi(C拡張)でパスワードをハッシュ化する

- `tests/test_tutorial/test_security/test_tutorial004.py::test_create_access_token` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_get_password_hash` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_incorrect_token` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_incorrect_token_type` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_login` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_login_incorrect_password` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_login_incorrect_username` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_no_token` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_openapi_schema` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_read_items` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_token` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_token_inactive_user` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_token_no_sub` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_token_no_username` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_token_nonexistent_user` ×2
- `tests/test_tutorial/test_security/test_tutorial004.py::test_verify_password` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_create_access_token` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_get_password_hash` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_incorrect_token` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_incorrect_token_type` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_login` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_login_incorrect_password` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_login_incorrect_username` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_no_token` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_openapi_schema` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_read_items` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_read_system_status` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_read_system_status_no_token` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_token` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_token_inactive_user` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_token_no_scope` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_token_no_sub` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_token_no_username` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_token_nonexistent_user` ×2
- `tests/test_tutorial/test_security/test_tutorial005.py::test_verify_password` ×2

### 対象外: 別スレッドで動くこと、スレッドの上限、スレッドどうしの同期を確かめている

- `tests/test_async_dependency_cleanup.py::test_cancel_scope_dependency_and_mixed_cleanup_order` ×8
- `tests/test_concurrency.py::test_asyncio_cancellation_in_body_runs_cleanup`
- `tests/test_concurrency.py::test_cancellation_waits_for_worker_and_cleanup` ×2
- `tests/test_concurrency.py::test_cancelled_body_exits_in_worker`
- `tests/test_concurrency.py::test_cancelled_request_closes_nested_sync_dependencies` ×2
- `tests/test_concurrency.py::test_cancelled_scope_exits_before_next_checkpoint`
- `tests/test_concurrency.py::test_cancelled_wait_for_worker_does_not_enter_or_exit`
- `tests/test_concurrency.py::test_cleanup_does_not_need_default_worker_capacity` ×2
- `tests/test_concurrency.py::test_cleanup_exception_propagates` ×3
- `tests/test_concurrency.py::test_contextmanager_returns_value_and_exits_in_worker`
- `tests/test_concurrency.py::test_exit_receives_body_exception` ×4
- `tests/test_dependency_concurrency.py::test_cancellation_holds_capacity_until_sync_cleanup_finishes` ×2
- `tests/test_dependency_concurrency.py::test_cancellation_waiting_for_entry_worker_releases_ownership`
- `tests/test_dependency_concurrency.py::test_declaration_survives_parameterless_and_inferred_dependencies`
- `tests/test_dependency_concurrency.py::test_resource_limit_allows_sync_endpoint_and_response_validation` ×4
- `tests/test_dependency_concurrency.py::test_shared_declaration_limits_both_routes_before_worker_entry` ×4
- `tests/test_frontend.py::test_auto_fallback_uses_index_when_404_is_missing`
- `tests/test_router_include_context.py::test_included_router_candidate_cache_is_thread_safe`
- `tests/test_sse.py::test_keepalive_ping_sync`
- `tests/test_telemetry/test_background.py::test_background_task_spans`
- `tests/test_telemetry/test_operations.py::test_native_operations_and_worker_context`
- `tests/test_telemetry/test_runtime.py::test_concurrent_provider_owner_wins` ×2
- `tests/test_telemetry/test_runtime.py::test_failed_registration_closes_new_exporter` ×2
- `tests/test_telemetry/test_runtime.py::test_lifespan_flush_runs_off_event_loop` ×3
- `tests/test_tutorial/test_opentelemetry/test_tutorial002.py::test_console_provider_example`
- `tests/test_tutorial/test_wsgi/test_tutorial001.py::test_flask`

### 対象外: 子プロセスを起動する(`git`、または別のPython)

- `tests/test_fastapi_cli.py::test_fastapi_cli`
- `tests/test_telemetry/test_background.py::test_background_task_integrations` ×3
- `tests/test_telemetry/test_environment_integrations.py::test_environment_export_with_existing_integrations` ×7
- `tests/test_telemetry/test_http.py::test_late_global_providers_enable_existing_app` ×2
- `tests/test_telemetry/test_integrations.py::test_api_only_and_no_implicit_sdk_import`
- `tests/test_telemetry/test_integrations.py::test_current_contrib` ×4
- `tests/test_telemetry/test_integrations.py::test_current_logfire` ×2
- `tests/test_telemetry/test_integrations.py::test_current_sentry` ×2
- `tests/test_telemetry/test_integrations.py::test_logfire_global_provider_without_fastapi_instrumentor`
- `tests/test_telemetry/test_native_integrations.py::test_logfire_native_spans_and_exception_logs`
- `tests/test_telemetry/test_native_integrations.py::test_sentry_standard_log_processor` ×2
- `tests/test_telemetry/test_runtime.py::test_external_globals_are_unchanged_when_auto_configuration_is_disabled` ×3
- `tests/test_telemetry/test_runtime.py::test_missing_sdk_warns_without_preventing_startup`
- `tests/test_telemetry/test_runtime.py::test_no_implicit_export` ×9
- `tests/test_telemetry/test_runtime.py::test_real_otlp_exception_export_without_traces_or_metrics`
- `tests/test_telemetry/test_runtime.py::test_real_otlp_export_and_repeated_lifespans` ×4
- `tests/test_translate.py::test_commit_translation_changes`

### 対象外: fastmcpがcryptography(Rustの拡張)を読み込む

- `tests/test_mcp.py::test_mcp_auth_and_discovery`
- `tests/test_mcp.py::test_mcp_lifespans_and_routes`
- `tests/test_mcp.py::test_mcp_preserves_request_app_in_middleware`
- `tests/test_mcp.py::test_mcp_rejects_duplicate_endpoint`
- `tests/test_mcp.py::test_mcp_rejects_late_auth`
- `tests/test_mcp.py::test_mcp_tools`
- `tests/test_tutorial/test_mcp/test_tutorial.py::test_get_stock` ×3
- `tests/test_tutorial/test_mcp/test_tutorial.py::test_stock_path_operation` ×2

### 対象外: 例がSQLiteを使う。`_sqlite3` がない

- `tests/test_tutorial/test_sql_databases/test_tutorial001.py::test_crud_app` ×2
- `tests/test_tutorial/test_sql_databases/test_tutorial001.py::test_openapi_schema` ×2
- `tests/test_tutorial/test_sql_databases/test_tutorial002.py::test_crud_app` ×2
- `tests/test_tutorial/test_sql_databases/test_tutorial002.py::test_openapi_schema` ×2

### 対象外: ソケットで待ち受けるサーバーを立てる

- `tests/test_telemetry/test_data.py::test_request_objects_are_not_exported`
- `tests/test_telemetry/test_runtime.py::test_otlp_collector_does_not_resolve_hostname`

### 対象外: 外部へのHTTPS接続を準備する。`_ssl` がない

- `tests/test_tutorial/test_events/test_github.py::test_client_lifespan` ×2

### 失敗: テストが `unittest.mock` の `autospec` で `APIRoute.get_route_handler` を差し替える。Cythonで変換した関数は `types.FunctionType` ではないので引数の数が合わず、`TypeError` になる

- `tests/test_router_include_context.py::test_included_api_routes_build_handlers_on_demand` ×3

### 失敗: Cythonで変換した関数はPythonの呼び出し履歴に載らない。`warnings.warn` の `stacklevel` が数える段がずれ、警告が利用者のコードではない行を指す

- `tests/test_frontend.py::test_check_dir_auto_router_warning_points_to_user_code`
- `tests/test_frontend.py::test_check_dir_auto_warns_in_development`

### 失敗: Cythonで変換した非同期ジェネレーターは、一度も読まれずに破棄されると「awaitされなかった」という警告を出す。HEADでは本文のストリームを読まないため、この警告をpytestが失敗として扱う。応答そのものは正しい

- `tests/test_head.py::test_head_does_not_consume_streams`

### 失敗: pydantic-extra-typesの `Color` を変換できない。FastAPIは起動時に見つかった場合だけ対応を登録するが、焼き込んだ構成にこのパッケージを含めていない

- `tests/test_jsonable_encoder.py::test_encode_color`

### 失敗: Cythonで変換した関数は、型の注釈をソースの文字列のまま持つ。`fastapi.applications` と `fastapi.routing` で同じ型の書き方が違う(`Dependency` と `params.Dependency`)ため、文字列では一致しない

- `tests/test_operations_signatures.py::test_signatures_consistency`

### スキップ

- `tests/benchmarks/test_general_performance.py`: Benchmark tests are skipped by default; run with --codspeed.
- `tests/benchmarks/test_openapi.py`: Benchmark tests are skipped by default; run with --codspeed.
- `tests/benchmarks/test_routing.py`: Benchmark tests are skipped by default; run with --codspeed.
- `tests/memory_benchmarks/test_dependency_graph.py`: Benchmark tests are skipped by default; run with --codspeed.
- `tests/memory_benchmarks/test_openapi.py`: Benchmark tests are skipped by default; run with --codspeed.
- `tests/memory_benchmarks/test_route_dependency_graph.py`: Benchmark tests are skipped by default; run with --codspeed.
- `tests/test_default_response_class.py::test_app`: requires orjson
- `tests/test_default_response_class.py::test_router_a`: requires orjson
- `tests/test_default_response_class.py::test_router_a_a`: requires orjson
- `tests/test_deprecated_responses.py::test_orjson_response_emits_deprecation_warning`: requires orjson
- `tests/test_deprecated_responses.py::test_orjson_response_returns_correct_data`: requires orjson
- `tests/test_deprecated_responses.py::test_ujson_response_emits_deprecation_warning`: requires ujson
- `tests/test_deprecated_responses.py::test_ujson_response_returns_correct_data`: requires ujson
- `tests/test_frontend.py::test_symlink_outside_directory_is_not_served`: symlinks are not supported
- `tests/test_orjson_response_class.py`: could not import 'orjson': No module named 'orjson'
- `tests/test_pydantic_v1_error.py`: requires python3.13-
- `tests/test_request_params/test_file/test_nullable_and_defaults.py::test_model_bytes_files_use_validation_aliases`: This Pydantic version does not preserve File metadata in models ×3
- `tests/test_telemetry/test_runtime.py::test_environment_export_initializes_after_fork`: POSIX worker lifecycle
- `tests/test_tutorial/test_custom_response/test_tutorial001.py`: could not import 'orjson': No module named 'orjson'
- `tests/test_tutorial/test_custom_response/test_tutorial001b.py`: could not import 'orjson': No module named 'orjson'
- `tests/test_tutorial/test_custom_response/test_tutorial009c.py`: could not import 'orjson': No module named 'orjson'
