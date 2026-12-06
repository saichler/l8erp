/*
© 2025 Sharon Aicler (saichler@gmail.com)
Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
*/

// Mobile Vendor Dashboard
(function() {
    'use strict';

    var VNDR = window.VNDR = window.VNDR || {};
    var fetch_ = Layer8DPortalDashboard.fetchCount;
    var sw = Layer8DPortalDashboard.scopeWhere;

    function card(icon, label, id) {
        return '<div class="l8-portal-m-card">' +
            '<div class="l8-portal-m-card-icon">' + icon + '</div>' +
            '<div class="l8-portal-m-card-label">' + label + '</div>' +
            '<div class="l8-portal-m-card-value" id="' + id + '">Loading...</div>' +
        '</div>';
    }

    VNDR.mobileDashboard = {
        render: function(container) {
            var vendorId = VNDR._scopeValue || '';

            container.innerHTML = '';
            container.insertAdjacentHTML('beforeend',
                '<div class="l8-portal-m-dashboard-cards">' +
                    card('🛒', 'Open Orders', 'vndr-m-orders-value') +
                    card('📄', 'Open Invoices', 'vndr-m-invoices-value') +
                    card('💰', 'Pending Payments', 'vndr-m-payments-value') +
                    card('📝', 'Open RFQs', 'vndr-m-rfqs-value') +
                '</div>' +
                '<div class="l8-portal-m-quick-section">' +
                    '<h3>Quick Actions</h3>' +
                    '<div class="l8-portal-m-quick-actions">' +
                        '<button class="l8-portal-m-quick-btn l8-portal-m-quick-btn-primary" onclick="MobileVNDR.loadSection(\'orders\')">View Orders</button>' +
                        '<button class="l8-portal-m-quick-btn l8-portal-m-quick-btn-secondary" onclick="MobileVNDR.loadSection(\'invoices\')">View Invoices</button>' +
                    '</div>' +
                '</div>');

            var w = sw('vendorId', vendorId, false);
            var wp = sw('vendorId', vendorId, true);

            // Open purchase orders (status 2=Approved or 3=Sent or 4=Partially Received)
            fetch_('/50/PurchOrder', 'select * from ScmPurchaseOrder where ' + wp + '(status=2 or status=3 or status=4) limit 1 page 0', function(total) {
                var el = document.getElementById('vndr-m-orders-value');
                if (el) el.textContent = total + ' orders';
            });

            // Open invoices (status 2=Submitted or 3=Approved or 4=Partially Paid or 6=Overdue)
            fetch_('/40/PurchInv', 'select * from PurchaseInvoice where ' + wp + '(status=2 or status=3 or status=4 or status=6) limit 1 page 0', function(total) {
                var el = document.getElementById('vndr-m-invoices-value');
                if (el) el.textContent = total + ' invoices';
            });

            // Pending payments (status 1=Pending or 2=Processing)
            fetch_('/40/VndrPmt', 'select * from VendorPayment where ' + wp + '(status=1 or status=2) limit 1 page 0', function(total) {
                var el = document.getElementById('vndr-m-payments-value');
                if (el) el.textContent = total + ' payments';
            });

            // Open RFQs (status 2=Submitted) -- RFQs carry no vendorId, so they are not scoped
            fetch_('/50/RFQ', 'select * from ScmRequestForQuotation where status=2 limit 1 page 0', function(total) {
                var el = document.getElementById('vndr-m-rfqs-value');
                if (el) el.textContent = total + ' RFQs';
            });
        }
    };
})();
