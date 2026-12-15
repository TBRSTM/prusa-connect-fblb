### Changed

- `POST /api/v1/devices/{device_id}/print` now requires `project_type` and `filament_owner`, each `business` or `personal`, and `filament_g`, the weight of filament in grams. `POST /api/v1/devices/{device_id}/commands` refuses `core.command.start_print` with 422. Before, a print took none of these fields and could also be started through the commands route. A client that starts prints adds the three fields and sends every print to the print route. The web app asks the person all three before every print, and fills the weight from the sliced file when the file names it

### Added

- The print list at `GET /api/v1/jobs` and the Jobs page show what each print was for, whose filament it used, its weight in grams and who started it. Who started it is named by principal and by username, to everyone who may observe the printer
- `DELETE /api/v1/jobs?before=<instant>` deletes the prints that ended before an instant, for an organization administrator, and the Jobs page offers it as Clear the list. Running prints and the newest print of each printer are kept
- `GET /api/v1/jobs/weights` sums the filament the finished prints took, by printer and by project type and filament owner. The Jobs page links to a Filament statistics page that shows these sums for the last week, month, year or all time
