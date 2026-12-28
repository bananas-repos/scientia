<?php
/**
 * scientia
 *
 * Copyright 2023 - 2026 Johannes Keßler
 *
 * https://www.bananas-playground.net/projekt/scientia/
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see http://www.gnu.org/licenses/gpl-3.0.
 */

mb_http_output('UTF-8');
mb_internal_encoding('UTF-8');
ini_set('error_reporting',-1); // E_ALL & E_STRICT

## check request
$_urlToParse = filter_var($_SERVER['QUERY_STRING'],FILTER_UNSAFE_RAW, FILTER_FLAG_STRIP_LOW);
if(!empty($_urlToParse)) {
    # see http://de2.php.net/manual/en/regexp.reference.unicode.php
    if(preg_match('/[\p{C}\p{M}\p{Sc}\p{Sk}\p{So}\p{Zl}\p{Zp}]/u',$_urlToParse) === 1) {
        die('Malformed request. Make sure you know what you are doing.');
    }
}

## config
require_once('config/config.php');

## set the error reporting
ini_set('log_errors',true);
if(DEBUG === true) {
    ini_set('display_errors',true);
}
else {
    ini_set('display_errors',false);
}

# time settings
date_default_timezone_set(TIMEZONE);

# required libs
require_once('lib/summoner.class.php');
require_once('lib/i18n.class.php');

Summoner::simpleAuth();
session_set_cookie_params([
    'httponly' => true,
    'secure' => isset($_SERVER['HTTPS']) && $_SERVER['HTTPS'] !== 'off',
    'samesite' => 'Strict'
]);
session_start();
if (!isset($_SESSION['scientia_csrf']) || !is_string($_SESSION['scientia_csrf'])) {
    $_SESSION['scientia_csrf'] = bin2hex(random_bytes(32));
}

# i18n
$i18n = new I18n();

## DB connection
$DB = new mysqli(DB_HOST, DB_USERNAME,DB_PASSWORD, DB_NAME);
if ($DB->connect_errno) exit('Can not connect to MySQL Server');
$DB->set_charset("utf8mb4");
$DB->query("SET collation_connection = 'utf8mb4_0900_ai_ci'");
$driver = new mysqli_driver();
$driver->report_mode = MYSQLI_REPORT_ERROR | MYSQLI_REPORT_STRICT;

# default values
$_year = date('Y');
$_month = date('m');
$_day = date('d');
$_id = '';
$_requestDateProvided = '';
$TemplateData = array();

# valid pages
$_validPages = array('list','entry');

$_view = 'list';
if(!empty($_GET['p'])) {
    $_view = trim($_GET['p']);
    $_view = Summoner::validate($_view,'nospace') ? $_view : 'list';

    if(!in_array($_view,$_validPages)) {
        $_view = "404";
    }
}

## the following $_ are used in edit and list
if(isset($_GET['y']) && Summoner::validate($_GET['y'], 'digit')) {
    $_year = trim($_GET['y']);
    $_requestDateProvided .= 'Y';
}
if(isset($_GET['m']) && Summoner::validate($_GET['m'], 'digit')) {
    $_month = trim($_GET['m']);
    $_requestDateProvided .= '-m';
}
if(isset($_GET['d']) && Summoner::validate($_GET['d'], 'digit')) {
    $_day = trim($_GET['d']);
    $_requestDateProvided .= '-d';
}

require_once 'view/'.$_view.'/'.$_view.'.php';

# header information
header('Content-type: text/html; charset=UTF-8');
header("Cache-Control: no-store, no-cache, must-revalidate, max-age=0");
header("Cache-Control: post-check=0, pre-check=0", false);
header("Pragma: no-cache");
if(isset($TemplateData['refresh']) && !empty($TemplateData['refresh'])) {
    header('Location: '.PATH_WEBROOT.$TemplateData['refresh']);
    exit();
}

require_once 'view/_head.php';
require_once 'view/'.$_view.'/'.$_view.'.html';
require_once 'view/_foot.php';

$DB->close();
