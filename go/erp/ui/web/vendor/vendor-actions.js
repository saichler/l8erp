/*
© 2025 Sharon Aicler (saichler@gmail.com)
Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
*/

// Vendor Portal Actions
// Writable rows (RFQs, supplier collaboration) open their edit form on click,
// so each action takes the vendor to the section that lists them.
(function() {
    'use strict';

    var VNDR = window.VNDR = window.VNDR || {};

    VNDR.actions = {
        respondToRFQ: function() {
            VNDR.loadSection('orders');
        },
        updateCollaboration: function() {
            VNDR.loadSection('collaboration');
        }
    };
})();
