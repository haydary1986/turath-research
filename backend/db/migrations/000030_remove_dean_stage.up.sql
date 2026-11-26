-- The college dean and the department scientific committee now approve on paper, on the
-- official form uploaded with the request; the portal no longer has a dean stage.
-- Requests waiting for the dean move on to scientific affairs, with the reason recorded.
WITH moved AS (
    UPDATE portal_requests SET status = 'pending', updated_at = NOW()
    WHERE status = 'pending_dean'
    RETURNING id
)
INSERT INTO portal_request_events (request_id, actor_id, from_status, to_status, note)
SELECT id, NULL, 'pending_dean', 'pending',
       'أُلغيت مرحلة موافقة عميد الكلية في البوابة (المصادقة ورقية ضمن الاستمارة)، فأُحيل الطلب إلى الشؤون العلمية.'
FROM moved;
