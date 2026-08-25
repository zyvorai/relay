const { getDefaultConfig } = require('expo/metro-config');

const config = getDefaultConfig(__dirname);

// Self-hosted webfonts (Archivo/Inter, see theme.js FONT + App.js useFonts)
// aren't in Metro's default asset extension list.
config.resolver.assetExts.push('woff2', 'woff');

module.exports = config;
