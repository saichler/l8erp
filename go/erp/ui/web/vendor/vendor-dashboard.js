/*
© 2025 Sharon Aicler (saichler@gmail.com)
Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
*/

// Vendor Portal Desktop Dashboard
(function() {
    'use strict';

    var VNDR = window.VNDR = window.VNDR || {};
    var fetch_ = Layer8DPortalDashboard.fetchCount;
    var sw = Layer8DPortalDashboard.scopeWhere;

    function card(icon, title, id) {
        return '<div class="l8-portal-card">' +
            '<div class="l8-portal-card-icon">' + icon + '</div>' +
            '<div class="l8-portal-card-content">' +
                '<h3>' + title + '</h3>' +
                '<div class="l8-portal-card-value" id="' + id + '">Loading...</div>' +
            '</div>' +
        '</div>';
    }

    VNDR.dashboard = {
        render: function(container) {
            var vendorId = VNDR._scopeValue || '';

            container.innerHTML = '';
            container.insertAdjacentHTML('beforeend', '<div class="l8-portal-dashboard">' +
                '<div class="l8-portal-dashboard-cards">' +
                    card('🛒', 'Open Orders', 'vndr-d-orders-value') +
                    card('📄', 'Open Invoices', 'vndr-d-invoices-value') +
                    card('💰', 'Pending Payments', 'vndr-d-payments-value') +
                    card('📝', 'Open RFQs', 'vndr-d-rfqs-value') +
                '</div>' +
                '<div class="l8-portal-dashboard-quick">' +
                    '<h3>Quick Actions</h3>' +
                    '<div class="l8-portal-quick-actions">' +
                        '<button class="layer8d-btn layer8d-btn-primary layer8d-btn-small" onclick="VNDR.loadSection(\'orders\')">View Orders</button>' +
                        '<button class="layer8d-btn layer8d-btn-secondary layer8d-btn-small" onclick="VNDR.loadSection(\'invoices\')">View Invoices</button>' +
                        '<button class="layer8d-btn layer8d-btn-secondary layer8d-btn-small" onclick="VNDR.loadSection(\'collaboration\')">Collaboration</button>' +
                    '</div>' +
                '</div>' +
            '</div>');

            var w = sw('vendorId', vendorId, false);
            var wp = sw('vendorId', vendorId, true);

            // Open purchase orders (status 2=Approved or 3=Sent or 4=Partially Received)
            fetch_('/50/PurchOrder', 'select * from ScmPurchaseOrder where ' + wp + '(status=2 or status=3 or status=4) limit 1 page 0', function(total) {
                var el = document.getElementById('vndr-d-orders-value');
                if (el) el.textContent = total + ' orders';
            });

            // Open invoices (status 2=Submitted or 3=Approved or 4=Partially Paid or 6=Overdue)
            fetch_('/40/PurchInv', 'select * from PurchaseInvoice where ' + wp + '(status=2 or status=3 or status=4 or status=6) limit 1 page 0', function(total) {
                var el = document.getElementById('vndr-d-invoices-value');
                if (el) el.textContent = total + ' invoices';
            });

            // Pending payments (status 1=Pending or 2=Processing)
            fetch_('/40/VndrPmt', 'select * from VendorPayment where ' + wp + '(status=1 or status=2) limit 1 page 0', function(total) {
                var el = document.getElementById('vndr-d-payments-value');
                if (el) el.textContent = total + ' payments';
            });

            // Open RFQs (status 2=Submitted) -- RFQs carry no vendorId, so they are not scoped
            fetch_('/50/RFQ', 'select * from ScmRequestForQuotation where status=2 limit 1 page 0', function(total) {
                var el = document.getElementById('vndr-d-rfqs-value');
                if (el) el.textContent = total + ' RFQs';
            });
        }
    };
})();
