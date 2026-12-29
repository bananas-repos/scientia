# Config changes

Update your existing `config.php` file with the following changes.
Missing those changes, errors will happen. See `config.php.default` for defaults.

## Constant rename

Rename `PATH_SYSTEMOUT` to `PATH_LOG`.

## Constant addition

Add the following line to your config file: `const LOGFILE = PATH_LOG.'/scientia.log';`

## Log directory rename

Rename the directory `systemout` to `log`.

# File changes

The file `api.php` has been dropped and replaced with dedicated `read.php` and `add.php`. You can savely remove `api.php`.

Remember to update any client you have to this URL change.

# Database changes

Run the following SQL to alter your existing database.

Replace `#REPLACE_ME#` with your `DB_PREFIX` setting.

**Attention**

If you use MariaDB, replace `utf8mb4_0900_ai_ci` with `utf8mb4_unicode_520_ci`

```
ALTER TABLE `#REPLACE_ME#_entry` CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
ALTER TABLE `#REPLACE_ME#_entry` CHANGE `ident` `ident` CHAR(4) CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_bin NOT NULL;
ALTER TABLE `#REPLACE_ME#_entry` CHANGE `words` `words` TEXT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL;
ALTER TABLE `#REPLACE_ME#_entry` CHANGE `body` `body` TEXT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci NOT NULL;
```
